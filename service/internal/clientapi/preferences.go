package clientapi

import (
	"context"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"connectrpc.com/connect"

	pb "github.com/wacky-tracky/wacky-tracky-server/gen/wacky-tracky/clientapi/v1"
	"github.com/wacky-tracky/wacky-tracky-server/internal/iamstore"
)

const maxDisplayNameRunes = 64

// userPreferencesStore is implemented by the SQLite IAM store; the armature-iam
// Store interface knows nothing about app-specific preferences.
type userPreferencesStore interface {
	GetUserPreferences(ctx context.Context, userID int) (iamstore.UserPreferencesRow, error)
	SaveUserPreferences(ctx context.Context, userID int, prefs iamstore.UserPreferencesRow) error
}

func (api *wackyTrackyClientService) preferencesStore() (userPreferencesStore, bool) {
	ps, ok := api.iamStore.(userPreferencesStore)
	return ps, ok
}

// GetUserPreferences returns the caller's own preferences (defaults if never saved).
func (api *wackyTrackyClientService) GetUserPreferences(ctx context.Context, req *connect.Request[pb.GetUserPreferencesRequest]) (*connect.Response[pb.GetUserPreferencesResponse], error) {
	au, err := api.requireAuth(ctx)
	if err != nil {
		return nil, err
	}
	res := &pb.GetUserPreferencesResponse{}
	ps, ok := api.preferencesStore()
	if !ok {
		return connect.NewResponse(res), nil
	}
	prefs, err := ps.GetUserPreferences(ctx, au.User.ID)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	res.DisplayName = prefs.DisplayName
	return connect.NewResponse(res), nil
}

// SaveUserPreferences updates the caller's own preferences; there is deliberately
// no user id in the request.
func (api *wackyTrackyClientService) SaveUserPreferences(ctx context.Context, req *connect.Request[pb.SaveUserPreferencesRequest]) (*connect.Response[pb.SaveUserPreferencesResponse], error) {
	au, err := api.requireWrite(ctx)
	if err != nil {
		return nil, err
	}
	ps, ok := api.preferencesStore()
	if !ok {
		return nil, unimplemented("user preferences")
	}
	displayName, err := normalizeDisplayName(req.Msg.DisplayName)
	if err != nil {
		return nil, err
	}
	if err := ps.SaveUserPreferences(ctx, au.User.ID, iamstore.UserPreferencesRow{DisplayName: displayName}); err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(&pb.SaveUserPreferencesResponse{
		StandardResponse: &pb.StandardResponse{Success: true, Message: "Preferences saved"},
		DisplayName:      displayName,
	}), nil
}

// normalizeDisplayName trims and collapses whitespace; empty is allowed (use username).
func normalizeDisplayName(raw string) (string, error) {
	name := strings.Join(strings.Fields(raw), " ")
	if utf8.RuneCountInString(name) > maxDisplayNameRunes {
		return "", invalidArgument(fmt.Sprintf("display name must be at most %d characters", maxDisplayNameRunes))
	}
	if strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return "", invalidArgument("display name must not contain control characters")
	}
	return name, nil
}

func (api *wackyTrackyClientService) fillDisplayName(ctx context.Context, userID int, res *pb.GetStatusResponse) {
	ps, ok := api.preferencesStore()
	if !ok || userID <= 0 {
		return
	}
	if prefs, err := ps.GetUserPreferences(ctx, userID); err == nil {
		res.DisplayName = prefs.DisplayName
	}
}
