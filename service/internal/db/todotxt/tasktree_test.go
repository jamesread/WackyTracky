package todotxt

import (
	"fmt"
	"maps"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	db "github.com/wacky-tracky/wacky-tracky-server/internal/db/model"
	. "github.com/wacky-tracky/wacky-tracky-server/internal/runtimeconfig"
)

// recursiveTaskTree is the reference behaviour GetTaskTree must match: the
// original ListTasks walk over GetTasks/GetSubtasks.
func recursiveTaskTree(tb testing.TB, d *TodoTxt, parentId, parentType string) ([]db.DBTask, map[string][]string) {
	tb.Helper()
	var items []db.DBTask
	var err error
	if parentType == "task" {
		items, err = d.GetSubtasks(parentId)
	} else {
		items, err = d.GetTasks(parentId)
	}
	require.NoError(tb, err)
	tasks := append([]db.DBTask{}, items...)
	ids := make([]string, 0, len(items))
	for _, it := range items {
		ids = append(ids, it.ID)
	}
	tree := map[string][]string{parentId: ids}
	for _, it := range items {
		sub, subTree := recursiveTaskTree(tb, d, it.ID, "task")
		tasks = append(tasks, sub...)
		maps.Copy(tree, subTree)
	}
	return tasks, tree
}

func TestTodoTxt_GetTaskTreeMatchesRecursiveWalk(t *testing.T) {
	_, cleanup := setTodotxtDir(t)
	defer cleanup()

	d, otherList := connectTodoTxtWithOtherList(t)

	mk := func(content, list, parent string) string {
		id, err := d.CreateTask(content, list, parent)
		require.NoError(t, err)
		return id
	}
	a := mk("A", "inbox", "")
	a1 := mk("A1", "inbox", a)
	mk("A1a", "inbox", a1)
	mk("A1b", "inbox", a1)
	done := mk("A2 done", "inbox", a)
	mk("A3", "inbox", a)
	mk("B", "inbox", "")
	c := mk("C", "inbox", "")
	mk("C1", "inbox", c)
	o := mk("Other", otherList, "")
	mk("Other1", otherList, o)
	require.NoError(t, d.DoneTask(done))

	for _, tc := range []struct{ parentId, parentType string }{
		{"inbox", "list"},
		{otherList, "list"},
		{a, "task"},
		{a1, "task"},
		{"missing", "list"},
	} {
		t.Run(tc.parentType+":"+tc.parentId, func(t *testing.T) {
			wantTasks, wantTree := recursiveTaskTree(t, d, tc.parentId, tc.parentType)
			gotTasks, gotTree, err := d.GetTaskTree(tc.parentId, tc.parentType)
			require.NoError(t, err)
			require.Len(t, gotTasks, len(wantTasks))
			for i := range wantTasks {
				assert.Equal(t, wantTasks[i].ID, gotTasks[i].ID, "order at %d", i)
				assert.Equal(t, wantTasks[i].CountSubitems, gotTasks[i].CountSubitems, "count for %s", wantTasks[i].Content)
			}
			assert.Equal(t, wantTree, gotTree)
		})
	}
}

func BenchmarkTodoTxt_TaskTree(b *testing.B) {
	orig := RuntimeConfig.Database.Database
	RuntimeConfig.Database.Database = b.TempDir()
	defer func() { RuntimeConfig.Database.Database = orig }()
	d := &TodoTxt{}
	if err := d.Connect(); err != nil {
		b.Fatal(err)
	}
	for i := range 200 {
		root, _ := d.CreateTask(fmt.Sprintf("root %d", i), "inbox", "")
		for j := range 9 {
			_, _ = d.CreateTask(fmt.Sprintf("child %d.%d", i, j), "inbox", root)
		}
	}
	b.Run("GetTaskTree", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, _, _ = d.GetTaskTree("inbox", "list")
		}
	})
	b.Run("Recursive", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, _ = recursiveTaskTree(b, d, "inbox", "list")
		}
	})
}
