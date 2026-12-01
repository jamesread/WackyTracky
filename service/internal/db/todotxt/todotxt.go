package todotxt

import (
	"bufio"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
	db "github.com/wacky-tracky/wacky-tracky-server/internal/db/model"
	"github.com/wacky-tracky/wacky-tracky-server/internal/runtimeconfig"
	"gopkg.in/yaml.v2"
)

const (
	defaultListID    = "inbox"
	defaultListName  = "Inbox"
	listsFilename    = "todotxt_lists.txt"
	searchesFilename = "searches.txt"
	tppFilename      = ".tpp.yaml"
)

// TodoTxt implements db.DB using todo.txt format files.
// See http://todotxt.org and https://github.com/todotxt/todo.txt
type TodoTxt struct {
	tagProperties     map[string]map[string]string
	reloadDebounce    chan struct{}
	watcher           *fsnotify.Watcher
	contextProperties map[string]map[string]string
	listsPath         string
	dir               string
	tppPath           string
	defaultListID     string
	donePath          string
	todoPath          string
	tasks             []*Task
	lists             []db.DBList
	mu                sync.RWMutex
}

func (d *TodoTxt) connectInitPaths() error {
	d.dir = runtimeconfig.RuntimeConfig.Database.Database
	if d.dir == "" {
		d.dir = "."
	}
	d.todoPath = filepath.Join(d.dir, "todo.txt")
	d.donePath = filepath.Join(d.dir, "done.txt")
	d.listsPath = filepath.Join(d.dir, listsFilename)
	d.tppPath = filepath.Join(d.dir, tppFilename)
	d.defaultListID = defaultListID
	if err := os.MkdirAll(d.dir, 0o750); err != nil {
		return fmt.Errorf("todotxt: create dir: %w", err)
	}
	return nil
}

func (d *TodoTxt) connectStartWatcher() {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		log.Warnf("todotxt: fsnotify new watcher: %v", err)
		return
	}
	if err := watcher.Add(d.dir); err != nil {
		log.Warnf("todotxt: fsnotify add %q: %v", d.dir, err)
		_ = watcher.Close()
		return
	}
	d.watcher = watcher
	d.reloadDebounce = make(chan struct{}, 1)
	go d.runReloadLoop()
	go d.runFileWatcher()
}

func (d *TodoTxt) Connect() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.connectInitPaths(); err != nil {
		return err
	}
	if err := d.loadLists(); err != nil {
		log.Warnf("todotxt: load lists: %v", err)
	}
	if err := d.loadTasks(); err != nil {
		return err
	}
	if err := d.loadTpp(); err != nil {
		log.Warnf("todotxt: load .tpp.yaml: %v", err)
	}
	d.connectStartWatcher()
	log.WithFields(log.Fields{
		"dir":   d.dir,
		"tasks": len(d.tasks),
		"lists": len(d.lists),
	}).Info("todotxt: connected")
	return nil
}

func fileTriggersReload(ev fsnotify.Event, todoBase, doneBase, listsBase, tppBase string) bool {
	if ev.Op&(fsnotify.Write|fsnotify.Create) == 0 {
		return false
	}
	base := filepath.Base(ev.Name)
	return base == todoBase || base == doneBase || base == listsBase || base == tppBase
}

// runFileWatcher watches the todotxt directory and reloads tasks/lists when todo.txt, done.txt, lists, or .tpp.yaml change.
func (d *TodoTxt) runFileWatcher() {
	todoBase := filepath.Base(d.todoPath)
	doneBase := filepath.Base(d.donePath)
	listsBase := filepath.Base(d.listsPath)
	tppBase := filepath.Base(d.tppPath)
	for ev := range d.watcher.Events {
		if !fileTriggersReload(ev, todoBase, doneBase, listsBase, tppBase) {
			continue
		}
		select {
		case d.reloadDebounce <- struct{}{}:
		default:
		}
	}
	close(d.reloadDebounce)
}

func (d *TodoTxt) doReload() {
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.loadTasks(); err != nil {
		log.Warnf("todotxt: reload tasks after file change: %v", err)
	}
	if err := d.loadLists(); err != nil {
		log.Warnf("todotxt: reload lists after file change: %v", err)
	}
	if err := d.loadTpp(); err != nil {
		log.Warnf("todotxt: reload .tpp.yaml after file change: %v", err)
	}
	log.Debug("todotxt: reloaded after file change")
}

// runReloadLoop consumes reload requests and debounces actual reloads.
func (d *TodoTxt) runReloadLoop() {
	const debounceDelay = 300 * time.Millisecond
	var timer *time.Timer
	for range d.reloadDebounce {
		if timer != nil {
			timer.Stop()
		}
		timer = time.AfterFunc(debounceDelay, d.doReload)
	}
	if timer != nil {
		timer.Stop()
	}
}

func (d *TodoTxt) Print() {
	d.mu.RLock()
	defer d.mu.RUnlock()
	log.Debugf("todotxt: %d tasks, %d lists", len(d.tasks), len(d.lists))
}

// Dir returns the todotxt data directory (for git status, etc.).
func (d *TodoTxt) Dir() string {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.dir
}

func shouldSkipTodoLine(line string) bool {
	line = strings.TrimSpace(line)
	return line == "" || strings.HasPrefix(line, "#")
}

// idlessTaskNamespace seeds IDs for lines that have no id: key yet.
var idlessTaskNamespace = uuid.MustParse("6f1d6b4e-3c8a-4f0e-9d55-2a7c1b9e8f30")

// ensureTaskIDs derives a missing ID from the line text and how many identical
// lines came before it, so every process and every reload agrees on it until a
// write persists it. A random ID here made such tasks readable but never writable.
func ensureTaskIDs(t *Task, line string, occurrence int) {
	if t.Metadata["id"] == "" {
		t.Metadata["id"] = uuid.NewSHA1(idlessTaskNamespace, []byte(line+"\n"+strconv.Itoa(occurrence))).String()
	}
	if t.Metadata["listid"] == "" {
		t.Metadata["listid"] = defaultListID
	}
}

func parseTodoLineToTask(line string) (*Task, bool) {
	if shouldSkipTodoLine(line) {
		return nil, true
	}
	t := ParseLine(strings.TrimSpace(line))
	if t == nil {
		return nil, true
	}
	return t, false
}

// closeQuietly closes a file that was only read from; a close error cannot lose data.
func closeQuietly(f *os.File) {
	_ = f.Close()
}

func readTasksFromPath(path string) ([]*Task, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer closeQuietly(f)
	var out []*Task
	seen := make(map[string]int)
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		t, skip := parseTodoLineToTask(line)
		if skip {
			continue
		}
		ensureTaskIDs(t, line, seen[line])
		seen[line]++
		out = append(out, t)
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("todotxt: read %s: %w", path, err)
	}
	return out, nil
}

func (d *TodoTxt) loadTasks() error {
	d.tasks = nil
	for _, path := range []string{d.todoPath, d.donePath} {
		tasks, err := readTasksFromPath(path)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return fmt.Errorf("todotxt: open %s: %w", path, err)
		}
		d.tasks = append(d.tasks, tasks...)
	}
	return nil
}

func parseListLineParts(line string) (id, title string) {
	parts := strings.SplitN(line, "\t", 2)
	id = strings.TrimSpace(parts[0])
	title = defaultListName
	if len(parts) > 1 {
		title = strings.TrimSpace(parts[1])
	}
	return id, title
}

func parseListLine(line string) (id, title string, skip bool) {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, "#") {
		return "", "", true
	}
	id, title = parseListLineParts(line)
	if id == "" || id == defaultListID {
		return "", "", true
	}
	return id, title, false
}

func (d *TodoTxt) loadLists() error {
	d.lists = []db.DBList{
		{ID: defaultListID, Title: defaultListName, CountTasks: 0},
	}
	f, err := os.Open(d.listsPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer closeQuietly(f)
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		id, title, skip := parseListLine(sc.Text())
		if skip {
			continue
		}
		d.lists = append(d.lists, db.DBList{ID: id, Title: title, CountTasks: 0})
	}
	return sc.Err()
}

func (d *TodoTxt) saveTasks() error {
	var incomplete, complete []string
	for _, t := range d.tasks {
		line := FormatLine(t)
		if t.Completed {
			complete = append(complete, line)
		} else {
			incomplete = append(incomplete, line)
		}
	}
	if err := os.WriteFile(d.todoPath, []byte(strings.Join(incomplete, "\n")+"\n"), 0o600); err != nil {
		return err
	}
	return os.WriteFile(d.donePath, []byte(strings.Join(complete, "\n")+"\n"), 0o600)
}

func (d *TodoTxt) saveLists() error {
	var lines []string
	for _, l := range d.lists {
		if l.ID == defaultListID {
			continue
		}
		lines = append(lines, l.ID+"\t"+l.Title)
	}
	return os.WriteFile(d.listsPath, []byte(strings.Join(lines, "\n")+"\n"), 0o600)
}

type tppYaml struct {
	Tags     map[string]map[string]string `yaml:"tags"`
	Contexts map[string]map[string]string `yaml:"contexts"`
}

func (d *TodoTxt) loadTpp() error {
	d.tagProperties = make(map[string]map[string]string)
	d.contextProperties = make(map[string]map[string]string)
	b, err := os.ReadFile(d.tppPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var data tppYaml
	if err := yaml.Unmarshal(b, &data); err != nil {
		return err
	}
	assignTppFromData(d, &data)
	return nil
}

func assignTppFromData(d *TodoTxt, data *tppYaml) {
	if data.Tags != nil {
		d.tagProperties = data.Tags
	}
	if data.Contexts != nil {
		d.contextProperties = data.Contexts
	}
}

func (d *TodoTxt) saveTpp() error {
	data := tppYaml{
		Tags:     d.tagProperties,
		Contexts: d.contextProperties,
	}
	b, err := yaml.Marshal(data)
	if err != nil {
		return err
	}
	return os.WriteFile(d.tppPath, b, 0o600)
}

func taskParentTypeAndID(t *Task) (parentType, parentID string) {
	parentID = t.Metadata["parent"]
	if parentID != "" {
		return "task", parentID
	}
	listID := t.Metadata["listid"]
	if listID == "" {
		listID = defaultListID
	}
	return "list", listID
}

func normalizePriority(p string) string {
	p = strings.ToUpper(strings.TrimSpace(p))
	if len(p) > 1 {
		return p[:1]
	}
	return p
}

func taskPriority(t *Task) string {
	if p := normalizePriority(t.Metadata["priority"]); p != "" {
		return p
	}
	if len(t.Priority) >= 2 && isValidPriorityChar(t.Priority[1]) {
		return normalizePriority(string(t.Priority[1]))
	}
	return ""
}

// fileMetadata holds the per-task fields read from metadata files (or inline as a fallback).
type fileMetadata struct {
	waitUntil string
	dueDate   string
	notes     string
}

func completionDateString(t *Task) string {
	if t.CompletionDate == nil {
		return ""
	}
	return t.CompletionDate.Format(time.DateOnly)
}

func taskToDB(t *Task, subcount int32, meta fileMetadata) db.DBTask {
	id := t.Metadata["id"]
	if id == "" {
		id = uuid.New().String()
	}
	parentType, parentID := taskParentTypeAndID(t)
	content := t.Description
	for _, p := range t.Projects {
		content += " +" + p
	}
	content = strings.TrimSpace(content)
	tags := make([]string, len(t.Tags))
	copy(tags, t.Tags)
	contexts := make([]string, len(t.Contexts))
	copy(contexts, t.Contexts)
	return db.DBTask{
		ID:            id,
		Content:       content,
		ParentId:      parentID,
		ParentType:    parentType,
		CountSubitems: subcount,
		Tags:          tags,
		Contexts:      contexts,
		WaitUntil:     strings.TrimSpace(meta.waitUntil),
		Priority:      taskPriority(t),
		DueDate:       strings.TrimSpace(meta.dueDate),
		Notes:         meta.notes,
		Completed:     t.Completed,
		CompletedAt:   completionDateString(t),
	}
}

func (d *TodoTxt) resolveTaskMetadataField(t *Task, field string) string {
	if v := strings.TrimSpace(d.getTaskMetadataField(t.Metadata["id"], field)); v != "" {
		return v
	}
	return strings.TrimSpace(t.Metadata[field])
}

func (d *TodoTxt) dbTaskFromTask(t *Task) db.DBTask {
	return d.dbTaskFromTaskWithCount(t, countSubtasks(d.tasks, t.Metadata["id"]))
}

func (d *TodoTxt) dbTaskFromTaskWithCount(t *Task, subcount int32) db.DBTask {
	return taskToDB(t, subcount, fileMetadata{
		waitUntil: d.resolveTaskMetadataField(t, "wait"),
		dueDate:   d.resolveTaskMetadataField(t, "due"),
		notes:     d.resolveTaskMetadataField(t, "notes"),
	})
}

func countSubtasks(tasks []*Task, taskID string) int32 {
	var n int32
	for _, t := range tasks {
		if t.Completed {
			continue
		}
		if t.Metadata["parent"] == taskID {
			n++
		}
	}
	return n
}

func addContextsToTagList(tags *[]db.DBTag, seen map[string]bool, contexts []string) {
	for _, c := range contexts {
		if seen[c] {
			continue
		}
		seen[c] = true
		*tags = append(*tags, db.DBTag{ID: c, Title: "@" + c})
	}
}

func addTagsToTagList(tags *[]db.DBTag, seen map[string]bool, tagList []string) {
	for _, tag := range tagList {
		key := "#" + tag
		if seen[key] {
			continue
		}
		seen[key] = true
		*tags = append(*tags, db.DBTag{ID: tag, Title: key})
	}
}

func (d *TodoTxt) GetTags() ([]db.DBTag, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	seen := make(map[string]bool)
	var tags []db.DBTag
	for _, t := range d.tasks {
		addContextsToTagList(&tags, seen, t.Contexts)
		addTagsToTagList(&tags, seen, t.Tags)
	}
	return tags, nil
}

func (d *TodoTxt) GetTask(id string) (*db.DBTask, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	for _, t := range d.tasks {
		if t.Metadata["id"] == id {
			ret := d.dbTaskFromTask(t)
			return &ret, nil
		}
	}
	return nil, nil
}

func isRootTaskInList(t *Task, listId string) bool {
	if t.Completed || t.Metadata["parent"] != "" {
		return false
	}
	lid := t.Metadata["listid"]
	if lid == "" {
		lid = defaultListID
	}
	return lid == listId
}

func (d *TodoTxt) GetTasks(listId string) ([]db.DBTask, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	var out []db.DBTask
	for _, t := range d.tasks {
		if !isRootTaskInList(t, listId) {
			continue
		}
		out = append(out, d.dbTaskFromTask(t))
	}
	return out, nil
}

func (d *TodoTxt) GetSubtasks(itemId string) ([]db.DBTask, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	var out []db.DBTask
	for _, t := range d.tasks {
		if t.Completed {
			continue
		}
		if t.Metadata["parent"] != itemId {
			continue
		}
		out = append(out, d.dbTaskFromTask(t))
	}
	return out, nil
}

// GetTaskTree returns the open tasks under a list or task in one pass over
// d.tasks, instead of a GetSubtasks scan (plus a countSubtasks scan per task)
// for every node in the tree.
func (d *TodoTxt) GetTaskTree(parentId string, parentType string) ([]db.DBTask, map[string][]string, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	w := &taskTreeWalker{
		d:        d,
		children: make(map[string][]*Task),
		counts:   make(map[string]int32),
		tree:     make(map[string][]string),
		visited:  make(map[string]bool),
	}
	w.index(parentId)
	roots := w.listRoots
	if parentType == "task" {
		roots = w.children[parentId]
	}
	w.visit(parentId, roots)
	return w.out, w.tree, nil
}

type taskTreeWalker struct {
	d         *TodoTxt
	children  map[string][]*Task
	counts    map[string]int32
	listRoots []*Task
	tree      map[string][]string
	visited   map[string]bool
	out       []db.DBTask
}

// index groups open tasks by parent, counts them, and collects root tasks of listId.
func (w *taskTreeWalker) index(listId string) {
	for _, t := range w.d.tasks {
		if t.Completed {
			continue
		}
		if p := t.Metadata["parent"]; p != "" {
			w.children[p] = append(w.children[p], t)
			w.counts[p]++
		} else if isRootTaskInList(t, listId) {
			w.listRoots = append(w.listRoots, t)
		}
	}
}

// visit appends a node's children, then descends into each, matching the order
// of the recursive GetTasks/GetSubtasks walk.
func (w *taskTreeWalker) visit(nodeId string, kids []*Task) {
	if w.visited[nodeId] {
		return // guard against parent cycles in hand-edited files
	}
	w.visited[nodeId] = true
	start := len(w.out)
	ids := make([]string, 0, len(kids))
	for _, k := range kids {
		dt := w.d.dbTaskFromTaskWithCount(k, w.counts[k.Metadata["id"]])
		w.out = append(w.out, dt)
		ids = append(ids, dt.ID)
	}
	w.tree[nodeId] = ids
	for i, k := range kids {
		w.visit(w.out[start+i].ID, w.children[k.Metadata["id"]])
	}
}

func countRootTasksByList(tasks []*Task) map[string]int32 {
	counts := make(map[string]int32)
	for _, t := range tasks {
		if t.Completed || t.Metadata["parent"] != "" {
			continue
		}
		lid := t.Metadata["listid"]
		if lid == "" {
			lid = defaultListID
		}
		counts[lid]++
	}
	return counts
}

func (d *TodoTxt) GetLists() ([]db.DBList, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	counts := countRootTasksByList(d.tasks)
	out := make([]db.DBList, len(d.lists))
	for i := range d.lists {
		out[i] = d.lists[i]
		out[i].CountTasks = counts[d.lists[i].ID]
	}
	return out, nil
}

func (d *TodoTxt) ensureParentHasProject(parentTaskId string) {
	for i := range d.tasks {
		if d.tasks[i].Metadata["id"] != parentTaskId {
			continue
		}
		if d.tasks[i].Metadata["project"] != "true" {
			d.tasks[i].Metadata["project"] = "true"
		}
		break
	}
}

func taskFromCreateContent(content string) *Task {
	t := ParseLine(content)
	if t == nil {
		t = &Task{Metadata: make(map[string]string)}
	}
	if t.Metadata == nil {
		t.Metadata = make(map[string]string)
	}
	return t
}

func (d *TodoTxt) CreateTask(content string, listId string, parentTaskId string) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	t := taskFromCreateContent(content)
	id := uuid.New().String()
	if listId == "" {
		listId = defaultListID
	}
	t.Metadata["id"] = id
	t.Metadata["listid"] = listId
	if parentTaskId != "" {
		t.Metadata["parent"] = parentTaskId
		d.ensureParentHasProject(parentTaskId)
	} else {
		delete(t.Metadata, "parent")
	}
	d.tasks = append(d.tasks, t)
	if err := d.saveTasks(); err != nil {
		return "", err
	}
	return id, nil
}

func (d *TodoTxt) CreateList(title string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	id := uuid.New().String()
	d.lists = append(d.lists, db.DBList{ID: id, Title: title, CountTasks: 0})
	return d.saveLists()
}

func (d *TodoTxt) UpdateList(id string, title string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	for i := range d.lists {
		if d.lists[i].ID == id {
			d.lists[i].Title = title
			return d.saveLists()
		}
	}
	return db.ErrListNotFound
}

func (d *TodoTxt) removeListByID(id string) bool {
	for i, l := range d.lists {
		if l.ID == id {
			d.lists = append(d.lists[:i], d.lists[i+1:]...)
			return true
		}
	}
	return false
}

func (d *TodoTxt) reassignTasksToDefaultList(listId string) {
	for _, t := range d.tasks {
		if t.Metadata["listid"] == listId {
			t.Metadata["listid"] = defaultListID
		}
	}
}

func (d *TodoTxt) DeleteList(id string) error {
	if id == defaultListID {
		return db.ErrDefaultListNotDeletable
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.removeListByID(id) {
		return db.ErrListNotFound
	}
	d.reassignTasksToDefaultList(id)
	if err := d.saveLists(); err != nil {
		return err
	}
	return d.saveTasks()
}

func searchableMatchesInclude(searchable string, include []string) bool {
	if len(include) == 0 {
		return true
	}
	for _, term := range include {
		if strings.Contains(searchable, term) {
			return true
		}
	}
	return false
}

func searchableMatchesExclude(searchable string, exclude []string) bool {
	for _, term := range exclude {
		if strings.Contains(searchable, term) {
			return true
		}
	}
	return false
}

func taskMatchesQuery(searchable string, include, exclude []string) bool {
	if !searchableMatchesInclude(searchable, include) {
		return false
	}
	return !searchableMatchesExclude(searchable, exclude)
}

// SearchTasks implements db.Searchable: freetext search over task content in memory.
// Only incomplete tasks (todo.txt) are searched; completed tasks (done.txt) are excluded.
// Query supports negation: "-word" excludes tasks containing "word". Other terms are required (any match).
// Example: "work -home" matches tasks containing "work" and not containing "home".
func (d *TodoTxt) SearchTasks(query string) ([]db.DBTask, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	include, exclude := parseSearchQuery(query)
	var out []db.DBTask
	for _, t := range d.tasks {
		if t.Completed {
			continue
		}
		searchable := strings.ToLower(buildSearchableTextWithAncestors(d.tasks, t))
		if !taskMatchesQuery(searchable, include, exclude) {
			continue
		}
		out = append(out, d.dbTaskFromTask(t))
	}
	return out, nil
}

func parseOneSearchTerm(w string) (term string, exclude bool) {
	w = strings.TrimSpace(w)
	if w == "" {
		return "", false
	}
	lower := strings.ToLower(w)
	if strings.HasPrefix(lower, "-") && len(lower) > 1 {
		return lower[1:], true
	}
	return lower, false
}

// parseSearchQuery splits query into include terms (plain words) and exclude terms (prefix "-").
func parseSearchQuery(query string) (include, exclude []string) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, nil
	}
	for w := range strings.FieldsSeq(query) {
		term, isExclude := parseOneSearchTerm(w)
		if term == "" {
			continue
		}
		if isExclude {
			exclude = append(exclude, term)
		} else {
			include = append(include, term)
		}
	}
	return include, exclude
}

func addUniquePrefixed(parts *[]string, seen map[string]struct{}, prefix string, items []string) {
	for _, p := range items {
		key := prefix + p
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		*parts = append(*parts, key)
	}
}

func collectUniqueIntoParts(parts *[]string, seen map[string]struct{}, projects, contexts, tags []string) {
	addUniquePrefixed(parts, seen, "+", projects)
	addUniquePrefixed(parts, seen, "@", contexts)
	addUniquePrefixed(parts, seen, "#", tags)
}

func findTaskByID(tasks []*Task, id string) *Task {
	for _, c := range tasks {
		if c.Metadata["id"] == id {
			return c
		}
	}
	return nil
}

// buildSearchableTextWithAncestors returns searchable text for t including projects, contexts, and tags from all ancestor tasks (so subtasks match when a parent has the tag/context).
func buildSearchableTextWithAncestors(tasks []*Task, t *Task) string {
	seen := make(map[string]struct{})
	var parts []string
	parts = append(parts, t.Description)
	collectUniqueIntoParts(&parts, seen, t.Projects, t.Contexts, t.Tags)
	parentID := t.Metadata["parent"]
	for parentID != "" {
		parent := findTaskByID(tasks, parentID)
		if parent == nil {
			break
		}
		collectUniqueIntoParts(&parts, seen, parent.Projects, parent.Contexts, parent.Tags)
		parentID = parent.Metadata["parent"]
	}
	return strings.Join(parts, " ")
}

func applyContentToTask(t *Task, content string) {
	desc, projects, contexts, tags, meta := ParseContent(content)
	t.Description = desc
	t.Projects = projects
	t.Contexts = contexts
	t.Tags = tags
	for k, v := range meta {
		if k == "id" || k == "listid" {
			continue
		}
		t.Metadata[k] = v
	}
}

// UpdateTask implements db.Updatable: update task content in memory and persist.
func (d *TodoTxt) UpdateTask(id string, content string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, t := range d.tasks {
		if t.Metadata["id"] != id {
			continue
		}
		applyContentToTask(t, content)
		return d.saveTasks()
	}
	return db.ErrTaskNotFound
}

// DoneTask marks a task as completed (moves it to done.txt) and persists.
func (d *TodoTxt) DoneTask(id string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, t := range d.tasks {
		if t.Metadata["id"] == id {
			t.Completed = true
			now := time.Now().UTC()
			t.CompletionDate = &now
			return d.saveTasks()
		}
	}
	return db.ErrTaskNotFound
}

// MoveTask implements db.TaskMover: move a task, with its subtasks, to another list.
// A subtask that is moved becomes a root task in the target list.
func (d *TodoTxt) MoveTask(taskId string, targetListId string) error {
	if targetListId == "" {
		targetListId = defaultListID
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.hasList(targetListId) {
		return db.ErrListNotFound
	}
	t := d.findOpenTask(taskId)
	if t == nil {
		return db.ErrTaskNotFound
	}
	delete(t.Metadata, "parent")
	d.setListForTaskTree(t, targetListId)
	return d.saveTasks()
}

// ReparentTask implements db.TaskReparenter: make a task (with its subtasks) a
// subtask of another open task, joining that task's list.
func (d *TodoTxt) ReparentTask(taskId string, parentTaskId string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	t := d.findOpenTask(taskId)
	parent := d.findOpenTask(parentTaskId)
	if t == nil || parent == nil {
		return db.ErrTaskNotFound
	}
	if d.isSelfOrDescendant(parent, taskId) {
		return db.ErrInvalidMove
	}
	t.Metadata["parent"] = parentTaskId
	d.ensureParentHasProject(parentTaskId)
	d.setListForTaskTree(t, listIDOf(parent))
	return d.saveTasks()
}

func listIDOf(t *Task) string {
	if lid := t.Metadata["listid"]; lid != "" {
		return lid
	}
	return defaultListID
}

// isSelfOrDescendant walks up from candidate; the seen set guards against
// parent cycles already present in a hand-edited todo.txt.
func (d *TodoTxt) isSelfOrDescendant(candidate *Task, ancestorId string) bool {
	seen := make(map[string]bool)
	for cur := candidate; cur != nil && !seen[cur.Metadata["id"]]; cur = findTaskByID(d.tasks, cur.Metadata["parent"]) {
		if cur.Metadata["id"] == ancestorId {
			return true
		}
		seen[cur.Metadata["id"]] = true
	}
	return false
}

// DeleteTask implements db.TaskDeleter: permanently remove a task, its subtasks
// (open or done) and their metadata files.
func (d *TodoTxt) DeleteTask(id string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.hasTask(id) {
		return db.ErrTaskNotFound
	}
	doomed := d.collectTaskTreeIDs(id)
	d.tasks = slices.DeleteFunc(d.tasks, func(t *Task) bool { return doomed[t.Metadata["id"]] })
	if err := d.saveTasks(); err != nil {
		return err
	}
	return d.removeMetadataDirs(doomed)
}

func (d *TodoTxt) collectTaskTreeIDs(rootId string) map[string]bool {
	ids := map[string]bool{rootId: true}
	queue := []string{rootId}
	for len(queue) > 0 {
		parentId := queue[0]
		queue = queue[1:]
		for _, t := range d.tasks {
			if id := t.Metadata["id"]; t.Metadata["parent"] == parentId && !ids[id] {
				ids[id] = true
				queue = append(queue, id)
			}
		}
	}
	return ids
}

func (d *TodoTxt) removeMetadataDirs(taskIds map[string]bool) error {
	for id := range taskIds {
		if err := os.RemoveAll(filepath.Join(d.dir, metadataDirName, sanitizeTaskIDForPath(id))); err != nil {
			return err
		}
	}
	return nil
}

// GetCompletedTasks implements db.CompletedTaskLister. todo.txt records completion
// per day, so since is compared by date and same-day tasks keep file order.
func (d *TodoTxt) GetCompletedTasks(since time.Time, listId string) ([]db.DBTask, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	sinceDay := ""
	if !since.IsZero() {
		sinceDay = since.UTC().Format(time.DateOnly)
	}
	var out []db.DBTask
	for _, t := range d.tasks {
		if isCompletedMatch(t, sinceDay, listId) {
			out = append(out, d.dbTaskFromTask(t))
		}
	}
	slices.SortStableFunc(out, func(a, b db.DBTask) int { return strings.Compare(b.CompletedAt, a.CompletedAt) })
	return out, nil
}

func isCompletedMatch(t *Task, sinceDay string, listId string) bool {
	if !t.Completed || (listId != "" && listIDOf(t) != listId) {
		return false
	}
	return completionDateString(t) >= sinceDay
}

func (d *TodoTxt) hasList(listId string) bool {
	for _, l := range d.lists {
		if l.ID == listId {
			return true
		}
	}
	return false
}

func (d *TodoTxt) hasTask(taskId string) bool {
	for _, t := range d.tasks {
		if t.Metadata["id"] == taskId {
			return true
		}
	}
	return false
}

func (d *TodoTxt) findOpenTask(taskId string) *Task {
	for _, t := range d.tasks {
		if t.Metadata["id"] == taskId && !t.Completed {
			return t
		}
	}
	return nil
}

// setListForTaskTree keeps descendants' listid in step with their root, because
// list counts and search results read listid directly rather than walking parents.
func (d *TodoTxt) setListForTaskTree(root *Task, listId string) {
	root.Metadata["listid"] = listId
	for _, t := range d.tasks {
		if t.Metadata["parent"] == root.Metadata["id"] {
			d.setListForTaskTree(t, listId)
		}
	}
}

// savedSearchWire reads searches.txt; accepts both old keys (ID, Title, Query) and new (id, name, query).
type savedSearchWire struct {
	ID    string
	Title string
	Query string
}

func (w *savedSearchWire) UnmarshalJSON(data []byte) error {
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	getStr := func(keys ...string) string {
		for _, k := range keys {
			if v, ok := raw[k].(string); ok && v != "" {
				return v
			}
		}
		return ""
	}
	w.ID = getStr("id", "ID")
	w.Title = getStr("name", "Title")
	w.Query = getStr("query", "Query")
	return nil
}

func (w savedSearchWire) toSavedSearch() db.SavedSearch {
	return db.SavedSearch{ID: w.ID, Title: w.Title, Query: w.Query}
}

// GetSavedSearches implements db.SavedSearchesStore: read saved searches from searches.txt.
func (d *TodoTxt) GetSavedSearches() ([]db.SavedSearch, error) {
	d.mu.RLock()
	path := filepath.Join(d.dir, searchesFilename)
	d.mu.RUnlock()
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var wire []savedSearchWire
	if err := json.Unmarshal(b, &wire); err != nil {
		return nil, err
	}
	list := make([]db.SavedSearch, len(wire))
	for i := range wire {
		list[i] = wire[i].toSavedSearch()
	}
	return list, nil
}

// SetSavedSearches implements db.SavedSearchesStore: write saved searches to searches.txt.
func (d *TodoTxt) SetSavedSearches(searches []db.SavedSearch) error {
	d.mu.RLock()
	path := filepath.Join(d.dir, searchesFilename)
	d.mu.RUnlock()
	b, err := json.MarshalIndent(searches, "", "\t")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o600)
}

const metadataDirName = "metadata"

func isLetterRune(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}

func isDigitRune(r rune) bool {
	return r >= '0' && r <= '9'
}

func isAlnumRune(r rune) bool {
	return isLetterRune(r) || isDigitRune(r)
}

func isAlnumOrDashUnderscore(r rune) bool {
	return isAlnumRune(r) || r == '-' || r == '_'
}

func sanitizeTaskIDForPath(taskId string) string {
	return strings.Map(func(r rune) rune {
		if isAlnumOrDashUnderscore(r) {
			return r
		}
		return '_'
	}, taskId)
}

func isSafeMetadataField(field string) bool {
	return field != "" && strings.IndexFunc(field, func(r rune) bool { return !isAlnumOrDashUnderscore(r) }) == -1
}

// metadataPath returns the path for a task's metadata field file: metadata/<taskid>/<field>.txt
func (d *TodoTxt) metadataPath(taskId, field string) string {
	return filepath.Join(d.dir, metadataDirName, sanitizeTaskIDForPath(taskId), field+".txt")
}

// getTaskMetadataField reads a single metadata field file; returns empty string if missing or on error.
func (d *TodoTxt) getTaskMetadataField(taskId, field string) string {
	p := d.metadataPath(taskId, field)
	b, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func (d *TodoTxt) readPriorityFromTasks(taskId string) string {
	for _, t := range d.tasks {
		if t.Metadata["id"] != taskId {
			continue
		}
		p := strings.TrimSpace(t.Metadata["priority"])
		if p == "" {
			return ""
		}
		if len(p) > 1 {
			p = p[:1]
		}
		return strings.ToUpper(p)
	}
	return ""
}

func (d *TodoTxt) readMetadataFieldFiles(taskId string, fields []string) (map[string]string, error) {
	out := make(map[string]string)
	for _, field := range fields {
		p := d.metadataPath(taskId, field)
		b, err := os.ReadFile(p)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, err
		}
		out[field] = string(b)
	}
	return out, nil
}

// GetTaskMetadata implements db.TaskMetadataStore: read metadata from task line (priority) and metadata/<taskid>/<field>.txt (notes, wait)
func (d *TodoTxt) GetTaskMetadata(taskId string) (map[string]string, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	out := make(map[string]string)
	if p := d.readPriorityFromTasks(taskId); p != "" {
		out["priority"] = p
	}
	fileMeta, err := d.readMetadataFieldFiles(taskId, []string{"notes", "wait", "due"})
	if err != nil {
		return nil, err
	}
	maps.Copy(out, fileMeta)
	return out, nil
}

func (d *TodoTxt) setPriorityInTaskLine(taskId, value string) error {
	value = strings.TrimSpace(value)
	if len(value) > 1 {
		value = value[:1]
	}
	value = strings.ToUpper(value)
	for _, t := range d.tasks {
		if t.Metadata["id"] != taskId {
			continue
		}
		if value == "" {
			delete(t.Metadata, "priority")
		} else {
			t.Metadata["priority"] = value
		}
		return d.saveTasks()
	}
	return db.ErrTaskNotFound
}

// SetTaskMetadata implements db.TaskMetadataStore: for "priority" write into task line as priority:X; else metadata/<taskid>/<field>.txt
func (d *TodoTxt) SetTaskMetadata(taskId, field, value string) error {
	// field becomes part of a file path, so it must not be able to escape the metadata dir.
	if !isSafeMetadataField(field) {
		return db.ErrInvalidMetadataField
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if field == "priority" {
		return d.setPriorityInTaskLine(taskId, value)
	}
	if !d.hasTask(taskId) {
		return db.ErrTaskNotFound
	}
	p := d.metadataPath(taskId, field)
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		return err
	}
	return os.WriteFile(p, []byte(value), 0o600)
}

func copyTpp(m map[string]map[string]string) map[string]map[string]string {
	if m == nil {
		return nil
	}
	out := make(map[string]map[string]string, len(m))
	for k, v := range m {
		inner := make(map[string]string, len(v))
		maps.Copy(inner, v)
		out[k] = inner
	}
	return out
}

// GetTaskPropertyProperties implements db.TaskPropertyPropertiesStore: read from .tpp.yaml
func (d *TodoTxt) GetTaskPropertyProperties() (tagProperties map[string]map[string]string, contextProperties map[string]map[string]string, err error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return copyTpp(d.tagProperties), copyTpp(d.contextProperties), nil
}

func (d *TodoTxt) setTagProperty(propertyName, key, value string) {
	if d.tagProperties == nil {
		d.tagProperties = make(map[string]map[string]string)
	}
	if d.tagProperties[propertyName] == nil {
		d.tagProperties[propertyName] = make(map[string]string)
	}
	if value == "" {
		delete(d.tagProperties[propertyName], key)
		if len(d.tagProperties[propertyName]) == 0 {
			delete(d.tagProperties, propertyName)
		}
	} else {
		d.tagProperties[propertyName][key] = value
	}
}

func (d *TodoTxt) setContextProperty(propertyName, key, value string) {
	if d.contextProperties == nil {
		d.contextProperties = make(map[string]map[string]string)
	}
	if d.contextProperties[propertyName] == nil {
		d.contextProperties[propertyName] = make(map[string]string)
	}
	if value == "" {
		delete(d.contextProperties[propertyName], key)
		if len(d.contextProperties[propertyName]) == 0 {
			delete(d.contextProperties, propertyName)
		}
	} else {
		d.contextProperties[propertyName][key] = value
	}
}

// SetTaskPropertyProperty implements db.TaskPropertyPropertiesStore: write one key for one tag or context into .tpp.yaml
func (d *TodoTxt) SetTaskPropertyProperty(propertyType, propertyName, key, value string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	propertyName = strings.TrimSpace(propertyName)
	if propertyName == "" {
		return nil
	}
	switch propertyType {
	case "tag":
		d.setTagProperty(propertyName, key, value)
	case "context":
		d.setContextProperty(propertyName, key, value)
	default:
		return db.ErrInvalidPropertyType
	}
	return d.saveTpp()
}
