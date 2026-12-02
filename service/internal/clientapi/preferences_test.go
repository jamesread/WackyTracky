package clientapi

import (
	"context"
	"strings"
	"testing"

	"connectrpc.com/authn"
	"connectrpc.com/connect"
	"github.com/jamesread/armature-iam/rbac"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	pb "github.com/wacky-tracky/wacky-tracky-server/gen/wacky-tracky/clientapi/v1"
	"github.com/wacky-tracky/wacky-tracky-server/internal/auth"
	"github.com/wacky-tracky/wacky-tracky-server/internal/db/dummy"
	"github.com/wacky-tracky/wacky-tracky-server/internal/iamstore"
)

func newPreferencesTestAPI(t *testing.T, usernames ...string) (*wackyTrackyClientService, map[string]context.Context) {
	t.Helper()
	st, err := iamstore.OpenMemory()
	require.NoError(t, err)
	t.Cleanup(func() { _ = st.Close() })
	api := GetNewClientAPI(&dummy.Dummy{}, st)

	ctxs := make(map[string]context.Context, len(usernames))
	for _, name := range usernames {
		id, err := st.CreateUserAccount(context.Background(), name, "", iamstore.UserCreatedByAdmin)
		require.NoError(t, err)
		user, err := st.GetUserByID(context.Background(), id)
		require.NoError(t, err)
		au := &auth.AuthenticatedUser{User: user, RBAC: &rbac.EffectiveRBAC{Permissions: map[string]bool{}}}
		ctxs[name] = authn.SetInfo(context.Background(), au)
	}
	return api, ctxs
}

func savePrefs(ctx context.Context, api *wackyTrackyClientService, displayName string) (*connect.Response[pb.SaveUserPreferencesResponse], error) {
	return api.SaveUserPreferences(ctx, connect.NewRequest(&pb.SaveUserPreferencesRequest{DisplayName: displayName}))
}

func TestUserPreferences_DefaultsWhenNeverSaved(t *testing.T) {
	api, ctxs := newPreferencesTestAPI(t, "alice")
	res, err := api.GetUserPreferences(ctxs["alice"], connect.NewRequest(&pb.GetUserPreferencesRequest{}))
	require.NoError(t, err)
	assert.Empty(t, res.Msg.DisplayName)
}

func TestUserPreferences_SaveRoundTripsAndShowsInStatus(t *testing.T) {
	api, ctxs := newPreferencesTestAPI(t, "alice", "bob")

	res, err := savePrefs(ctxs["alice"], api, "  Alice   Smith ")
	require.NoError(t, err)
	assert.True(t, res.Msg.StandardResponse.Success)
	assert.Equal(t, "Alice Smith", res.Msg.DisplayName, "whitespace is trimmed and collapsed")

	got, err := api.GetUserPreferences(ctxs["alice"], connect.NewRequest(&pb.GetUserPreferencesRequest{}))
	require.NoError(t, err)
	assert.Equal(t, "Alice Smith", got.Msg.DisplayName)

	status, err := api.GetStatus(ctxs["alice"], connect.NewRequest(&pb.GetStatusRequest{}))
	require.NoError(t, err)
	assert.Equal(t, "alice", status.Msg.Username)
	assert.Equal(t, "Alice Smith", status.Msg.DisplayName)

	// Saving is scoped to the caller: bob is unaffected.
	bob, err := api.GetStatus(ctxs["bob"], connect.NewRequest(&pb.GetStatusRequest{}))
	require.NoError(t, err)
	assert.Empty(t, bob.Msg.DisplayName)

	// Saving again updates; empty clears back to the username.
	_, err = savePrefs(ctxs["alice"], api, "Al")
	require.NoError(t, err)
	_, err = savePrefs(ctxs["alice"], api, "   ")
	require.NoError(t, err)
	status, err = api.GetStatus(ctxs["alice"], connect.NewRequest(&pb.GetStatusRequest{}))
	require.NoError(t, err)
	assert.Empty(t, status.Msg.DisplayName)
}

func TestUserPreferences_RejectsInvalidDisplayNames(t *testing.T) {
	api, ctxs := newPreferencesTestAPI(t, "alice")
	for name, value := range map[string]string{
		"too long":      strings.Repeat("é", maxDisplayNameRunes+1),
		"control chars": "Alice\x00",
	} {
		t.Run(name, func(t *testing.T) {
			_, err := savePrefs(ctxs["alice"], api, value)
			require.Error(t, err)
			assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
		})
	}
	_, err := savePrefs(ctxs["alice"], api, strings.Repeat("é", maxDisplayNameRunes))
	require.NoError(t, err, "limit counts characters, not bytes")
}

func TestUserPreferences_RequireAuthentication(t *testing.T) {
	api, _ := newPreferencesTestAPI(t)
	_, err := api.GetUserPreferences(context.Background(), connect.NewRequest(&pb.GetUserPreferencesRequest{}))
	assert.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err))
	_, err = savePrefs(context.Background(), api, "x")
	assert.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err))
}

func TestUserPreferences_ReadOnlyAPIKeyCannotSave(t *testing.T) {
	api, ctxs := newPreferencesTestAPI(t, "alice")
	au := auth.UserFromContext(ctxs["alice"])
	ro := *au
	ro.ReadOnly = true
	_, err := savePrefs(authn.SetInfo(context.Background(), &ro), api, "x")
	assert.Equal(t, connect.CodePermissionDenied, connect.CodeOf(err))
}
