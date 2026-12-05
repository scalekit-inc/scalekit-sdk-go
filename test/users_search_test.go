package test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/scalekit-inc/scalekit-sdk-go/v2"
	"github.com/scalekit-inc/scalekit-sdk-go/v2/pkg/grpc/scalekit/v1/users"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// searchFixture is an organization with two members whose emails share a
// unique token, so searches in a shared environment match only these users.
type searchFixture struct {
	orgID   string
	token   string
	userIDs []string
	extIDs  []string
}

// newSearchFixture creates the organization and users; everything is deleted
// in t.Cleanup.
func newSearchFixture(t *testing.T) searchFixture {
	t.Helper()
	ctx := t.Context()

	orgID := createOrg(t, ctx, TestOrgName, UniqueSuffix())
	t.Cleanup(func() { DeleteTestOrganization(t, context.WithoutCancel(ctx), orgID) })

	f := searchFixture{orgID: orgID, token: fmt.Sprintf("srch%d", time.Now().UnixNano())}
	for i := range 2 {
		extID := fmt.Sprintf("%s-%d", UniqueSuffix(), i)
		created, err := client.User().CreateUserAndMembership(ctx, orgID, &users.CreateUser{
			Email:      fmt.Sprintf("%s.%d@example.com", f.token, i),
			ExternalId: &extID,
		}, false)
		require.NoError(t, err)
		require.NotNil(t, created)
		require.NotEmpty(t, created.GetUser().GetId())
		userID := created.GetUser().GetId()
		t.Cleanup(func() { _ = client.User().DeleteUser(context.WithoutCancel(ctx), userID) })
		f.userIDs = append(f.userIDs, userID)
		f.extIDs = append(f.extIDs, extID)
	}
	return f
}

func userIDsOf(list []*users.User) []string {
	ids := make([]string, 0, len(list))
	for _, u := range list {
		ids = append(ids, u.GetId())
	}
	return ids
}

func TestUser_SearchUsers(t *testing.T) {
	f := newSearchFixture(t)
	ctx := t.Context()

	t.Run("email substring, case-insensitive", func(t *testing.T) {
		resp, err := client.User().SearchUsers(ctx, "SRCH"+f.token[len("srch"):], &scalekit.SearchUsersOptions{PageSize: 10})
		require.NoError(t, err)
		require.NotNil(t, resp)
		assert.ElementsMatch(t, f.userIDs, userIDsOf(resp.GetUsers()))
		assert.Equal(t, uint32(2), resp.GetTotalSize())
	})

	t.Run("user ID matches exactly", func(t *testing.T) {
		resp, err := client.User().SearchUsers(ctx, f.userIDs[0], nil)
		require.NoError(t, err)
		require.NotNil(t, resp)
		assert.Equal(t, []string{f.userIDs[0]}, userIDsOf(resp.GetUsers()))
	})

	t.Run("external ID matches exactly", func(t *testing.T) {
		resp, err := client.User().SearchUsers(ctx, f.extIDs[1], nil)
		require.NoError(t, err)
		require.NotNil(t, resp)
		assert.Equal(t, []string{f.userIDs[1]}, userIDsOf(resp.GetUsers()))
	})

	t.Run("pages with a small page size", func(t *testing.T) {
		first, err := client.User().SearchUsers(ctx, f.token, &scalekit.SearchUsersOptions{PageSize: 1})
		require.NoError(t, err)
		require.NotNil(t, first)
		require.Len(t, first.GetUsers(), 1)
		require.NotEmpty(t, first.GetNextPageToken())

		second, err := client.User().SearchUsers(ctx, f.token, &scalekit.SearchUsersOptions{
			PageSize:  1,
			PageToken: first.GetNextPageToken(),
		})
		require.NoError(t, err)
		require.NotNil(t, second)
		require.Len(t, second.GetUsers(), 1)
		assert.ElementsMatch(t, f.userIDs, append(userIDsOf(first.GetUsers()), userIDsOf(second.GetUsers())...))
	})

	t.Run("no match returns an empty list", func(t *testing.T) {
		resp, err := client.User().SearchUsers(ctx, f.token+"-nomatch", nil)
		require.NoError(t, err)
		require.NotNil(t, resp)
		assert.Empty(t, resp.GetUsers())
		assert.Zero(t, resp.GetTotalSize())
	})

	t.Run("query shorter than the server minimum is InvalidArgument", func(t *testing.T) {
		resp, err := client.User().SearchUsers(ctx, "ab", nil)
		assert.Nil(t, resp)
		require.Error(t, err)
		assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	})

	t.Run("page size above the server maximum is InvalidArgument", func(t *testing.T) {
		resp, err := client.User().SearchUsers(ctx, f.token, &scalekit.SearchUsersOptions{PageSize: 31})
		assert.Nil(t, resp)
		require.Error(t, err)
		assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	})

	t.Run("empty query returns ErrQueryRequired", func(t *testing.T) {
		resp, err := client.User().SearchUsers(ctx, "", nil)
		assert.Nil(t, resp)
		require.Error(t, err)
		assert.ErrorIs(t, err, scalekit.ErrQueryRequired)
	})
}

func TestUser_SearchOrganizationUsers(t *testing.T) {
	f := newSearchFixture(t)
	ctx := t.Context()

	t.Run("finds members of the organization", func(t *testing.T) {
		resp, err := client.User().SearchOrganizationUsers(ctx, f.orgID, f.token, &scalekit.SearchUsersOptions{PageSize: 10})
		require.NoError(t, err)
		require.NotNil(t, resp)
		assert.ElementsMatch(t, f.userIDs, userIDsOf(resp.GetUsers()))
	})

	t.Run("excludes users of other organizations", func(t *testing.T) {
		resp, err := client.User().SearchOrganizationUsers(ctx, testOrg, f.token, nil)
		require.NoError(t, err)
		require.NotNil(t, resp)
		assert.Empty(t, resp.GetUsers())
	})

	t.Run("pages with a small page size", func(t *testing.T) {
		first, err := client.User().SearchOrganizationUsers(ctx, f.orgID, f.token, &scalekit.SearchUsersOptions{PageSize: 1})
		require.NoError(t, err)
		require.NotNil(t, first)
		require.Len(t, first.GetUsers(), 1)
		require.NotEmpty(t, first.GetNextPageToken())

		second, err := client.User().SearchOrganizationUsers(ctx, f.orgID, f.token, &scalekit.SearchUsersOptions{
			PageSize:  1,
			PageToken: first.GetNextPageToken(),
		})
		require.NoError(t, err)
		require.NotNil(t, second)
		require.Len(t, second.GetUsers(), 1)
		assert.ElementsMatch(t, f.userIDs, append(userIDsOf(first.GetUsers()), userIDsOf(second.GetUsers())...))
	})

	t.Run("deleted organization returns an empty list", func(t *testing.T) {
		goneOrg := createOrg(t, ctx, TestOrgName, UniqueSuffix())
		t.Cleanup(func() { DeleteTestOrganization(t, context.WithoutCancel(ctx), goneOrg) })
		require.NoError(t, client.Organization().DeleteOrganization(ctx, goneOrg))

		resp, err := client.User().SearchOrganizationUsers(ctx, goneOrg, f.token, nil)
		require.NoError(t, err)
		require.NotNil(t, resp)
		assert.Empty(t, resp.GetUsers())
	})

	t.Run("query shorter than the server minimum is InvalidArgument", func(t *testing.T) {
		resp, err := client.User().SearchOrganizationUsers(ctx, f.orgID, "ab", nil)
		assert.Nil(t, resp)
		require.Error(t, err)
		assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
	})

	t.Run("empty organization ID returns ErrOrganizationIdRequired", func(t *testing.T) {
		resp, err := client.User().SearchOrganizationUsers(ctx, "", f.token, nil)
		assert.Nil(t, resp)
		require.Error(t, err)
		assert.ErrorIs(t, err, scalekit.ErrOrganizationIdRequired)
	})

	t.Run("empty query returns ErrQueryRequired", func(t *testing.T) {
		resp, err := client.User().SearchOrganizationUsers(ctx, f.orgID, "", nil)
		assert.Nil(t, resp)
		require.Error(t, err)
		assert.ErrorIs(t, err, scalekit.ErrQueryRequired)
	})
}
