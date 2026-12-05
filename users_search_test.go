package scalekit

import (
	"context"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	usersv1 "github.com/scalekit-inc/scalekit-sdk-go/v2/pkg/grpc/scalekit/v1/users"
	"github.com/scalekit-inc/scalekit-sdk-go/v2/pkg/grpc/scalekit/v1/users/usersconnect"
)

// fakeUserSearchServer is an in-process UserService that records the search
// requests it receives and answers with canned responses or errors.
type fakeUserSearchServer struct {
	usersconnect.UnimplementedUserServiceHandler

	mu         sync.Mutex
	calls      int
	header     http.Header
	searchReq  *usersv1.SearchUsersRequest
	orgReq     *usersv1.SearchOrganizationUsersRequest
	searchResp *usersv1.SearchUsersResponse
	orgResp    *usersv1.SearchOrganizationUsersResponse
	err        error
}

func (f *fakeUserSearchServer) SearchUsers(_ context.Context, req *connect.Request[usersv1.SearchUsersRequest]) (*connect.Response[usersv1.SearchUsersResponse], error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	f.header = req.Header().Clone()
	f.searchReq = req.Msg
	if f.err != nil {
		return nil, f.err
	}
	return connect.NewResponse(f.searchResp), nil
}

func (f *fakeUserSearchServer) SearchOrganizationUsers(_ context.Context, req *connect.Request[usersv1.SearchOrganizationUsersRequest]) (*connect.Response[usersv1.SearchOrganizationUsersResponse], error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	f.header = req.Header().Clone()
	f.orgReq = req.Msg
	if f.err != nil {
		return nil, f.err
	}
	return connect.NewResponse(f.orgResp), nil
}

func (f *fakeUserSearchServer) lastSearch() *usersv1.SearchUsersRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.searchReq
}

func (f *fakeUserSearchServer) lastOrg() *usersv1.SearchOrganizationUsersRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.orgReq
}

func (f *fakeUserSearchServer) lastHeader() http.Header {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.header
}

func (f *fakeUserSearchServer) callCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

// newSearchTestService starts an HTTP/2 TLS test server hosting fake and
// returns a userService wired to it the same way newUserClient wires the
// real one (gRPC protocol, SDK header interceptor). An access token is
// preloaded so no token request is made.
func newSearchTestService(t *testing.T, fake *fakeUserSearchServer) UserService {
	t.Helper()
	mux := http.NewServeMux()
	mux.Handle(usersconnect.NewUserServiceHandler(fake))
	srv := httptest.NewUnstartedServer(mux)
	srv.EnableHTTP2 = true
	srv.StartTLS()
	t.Cleanup(srv.Close)

	core := newCoreClient(srv.URL, "test-client", "test-secret")
	token := "test-access-token"
	core.accessToken.Store(&token)

	return &userService{
		coreClient: core,
		client: usersconnect.NewUserServiceClient(
			srv.Client(),
			srv.URL,
			connect.WithGRPC(),
			connect.WithInterceptors(newHeaderInterceptor(core)),
		),
	}
}

func TestSearchUsers_SendsQueryAndOptions(t *testing.T) {
	fake := &fakeUserSearchServer{searchResp: &usersv1.SearchUsersResponse{
		Users:         []*usersv1.User{{Id: "usr_1", Email: "ada@example.com"}},
		NextPageToken: "next",
		PrevPageToken: "prev",
		TotalSize:     3,
	}}
	svc := newSearchTestService(t, fake)

	resp, err := svc.SearchUsers(t.Context(), "example.com", &SearchUsersOptions{PageSize: 2, PageToken: "tok"})
	require.NoError(t, err)
	require.NotNil(t, resp)

	require.NotNil(t, fake.lastSearch())
	assert.Equal(t, "example.com", fake.lastSearch().GetQuery())
	assert.Equal(t, uint32(2), fake.lastSearch().GetPageSize())
	assert.Equal(t, "tok", fake.lastSearch().GetPageToken())

	require.Len(t, resp.GetUsers(), 1)
	assert.Equal(t, "usr_1", resp.GetUsers()[0].GetId())
	assert.Equal(t, "next", resp.GetNextPageToken())
	assert.Equal(t, "prev", resp.GetPrevPageToken())
	assert.Equal(t, uint32(3), resp.GetTotalSize())

	assert.Equal(t, "20261205", fake.lastHeader().Get("x-api-version"))
	assert.Equal(t, "Bearer test-access-token", fake.lastHeader().Get("Authorization"))
}

func TestSearchUsers_NilOptionsUsesServerDefaults(t *testing.T) {
	fake := &fakeUserSearchServer{searchResp: &usersv1.SearchUsersResponse{}}
	svc := newSearchTestService(t, fake)

	resp, err := svc.SearchUsers(t.Context(), "usr_123", nil)
	require.NoError(t, err)
	require.NotNil(t, resp)

	require.NotNil(t, fake.lastSearch())
	assert.Equal(t, "usr_123", fake.lastSearch().GetQuery())
	assert.Zero(t, fake.lastSearch().GetPageSize())
	assert.Empty(t, fake.lastSearch().GetPageToken())
	assert.Empty(t, resp.GetUsers())
}

// TestSearchUsers_QuerySentVerbatim proves the SDK neither trims nor
// length-checks a non-empty query: those rules belong to the server.
func TestSearchUsers_QuerySentVerbatim(t *testing.T) {
	fake := &fakeUserSearchServer{searchResp: &usersv1.SearchUsersResponse{}}
	svc := newSearchTestService(t, fake)

	for _, q := range []string{"  ada  ", "a"} {
		_, err := svc.SearchUsers(t.Context(), q, nil)
		require.NoError(t, err)
		require.NotNil(t, fake.lastSearch())
		assert.Equal(t, q, fake.lastSearch().GetQuery())
	}
}

func TestSearchOrganizationUsers_SendsQueryAndOptions(t *testing.T) {
	externalID := "ext-2"
	fake := &fakeUserSearchServer{orgResp: &usersv1.SearchOrganizationUsersResponse{
		Users:         []*usersv1.User{{Id: "usr_2", ExternalId: &externalID}},
		NextPageToken: "next",
		TotalSize:     1,
	}}
	svc := newSearchTestService(t, fake)

	resp, err := svc.SearchOrganizationUsers(t.Context(), "org_1", "ext-2", &SearchUsersOptions{PageSize: 30, PageToken: "tok"})
	require.NoError(t, err)
	require.NotNil(t, resp)

	require.NotNil(t, fake.lastOrg())
	assert.Equal(t, "org_1", fake.lastOrg().GetOrganizationId())
	assert.Equal(t, "ext-2", fake.lastOrg().GetQuery())
	assert.Equal(t, uint32(30), fake.lastOrg().GetPageSize())
	assert.Equal(t, "tok", fake.lastOrg().GetPageToken())

	require.Len(t, resp.GetUsers(), 1)
	assert.Equal(t, "usr_2", resp.GetUsers()[0].GetId())
	assert.Equal(t, "next", resp.GetNextPageToken())
	assert.Equal(t, uint32(1), resp.GetTotalSize())
	assert.Equal(t, "20261205", fake.lastHeader().Get("x-api-version"))
}

func TestSearchOrganizationUsers_EmptyResultIsNotAnError(t *testing.T) {
	fake := &fakeUserSearchServer{orgResp: &usersv1.SearchOrganizationUsersResponse{}}
	svc := newSearchTestService(t, fake)

	resp, err := svc.SearchOrganizationUsers(t.Context(), "org_unknown", "nobody", nil)
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Empty(t, resp.GetUsers())
	assert.Zero(t, resp.GetTotalSize())
}

// TestSearchUsers_RejectsInvalidInputBeforeRequest proves every client-side
// check returns its sentinel without reaching the server.
func TestSearchUsers_RejectsInvalidInputBeforeRequest(t *testing.T) {
	cases := []struct {
		name    string
		call    func(context.Context, UserService) error
		wantErr error
	}{
		{
			name: "SearchUsers empty query",
			call: func(ctx context.Context, s UserService) error {
				_, err := s.SearchUsers(ctx, "", nil)
				return err
			},
			wantErr: ErrQueryRequired,
		},
		{
			name: "SearchUsers negative page size",
			call: func(ctx context.Context, s UserService) error {
				_, err := s.SearchUsers(ctx, "ada", &SearchUsersOptions{PageSize: -1})
				return err
			},
			wantErr: ErrInvalidPageSize,
		},
		{
			name: "SearchOrganizationUsers empty organization ID",
			call: func(ctx context.Context, s UserService) error {
				_, err := s.SearchOrganizationUsers(ctx, "", "ada", nil)
				return err
			},
			wantErr: ErrOrganizationIdRequired,
		},
		{
			name: "SearchOrganizationUsers empty query",
			call: func(ctx context.Context, s UserService) error {
				_, err := s.SearchOrganizationUsers(ctx, "org_1", "", nil)
				return err
			},
			wantErr: ErrQueryRequired,
		},
		{
			name: "SearchOrganizationUsers negative page size",
			call: func(ctx context.Context, s UserService) error {
				_, err := s.SearchOrganizationUsers(ctx, "org_1", "ada", &SearchUsersOptions{PageSize: -5})
				return err
			},
			wantErr: ErrInvalidPageSize,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fake := &fakeUserSearchServer{}
			svc := newSearchTestService(t, fake)

			err := tc.call(t.Context(), svc)
			require.Error(t, err)
			require.ErrorIs(t, err, tc.wantErr)
			assert.Zero(t, fake.callCount(), "no request may be sent")
		})
	}
}

// TestSearchUsers_PageSizeUint32Bounds proves the range check sits exactly
// at the uint32 limit of the wire type: the maximum is sent, one more is
// rejected locally instead of wrapping around.
func TestSearchUsers_PageSizeUint32Bounds(t *testing.T) {
	if strconv.IntSize < 64 {
		t.Skip("int cannot exceed the uint32 range on this platform")
	}
	maxWire := uint64(math.MaxUint32)
	atMax := int(maxWire)
	tooLarge := int(maxWire + 1)

	t.Run("max is sent", func(t *testing.T) {
		fake := &fakeUserSearchServer{
			searchResp: &usersv1.SearchUsersResponse{},
			orgResp:    &usersv1.SearchOrganizationUsersResponse{},
		}
		svc := newSearchTestService(t, fake)

		_, err := svc.SearchUsers(t.Context(), "ada", &SearchUsersOptions{PageSize: atMax})
		require.NoError(t, err)
		require.NotNil(t, fake.lastSearch())
		assert.Equal(t, uint32(math.MaxUint32), fake.lastSearch().GetPageSize())

		_, err = svc.SearchOrganizationUsers(t.Context(), "org_1", "ada", &SearchUsersOptions{PageSize: atMax})
		require.NoError(t, err)
		require.NotNil(t, fake.lastOrg())
		assert.Equal(t, uint32(math.MaxUint32), fake.lastOrg().GetPageSize())
	})

	t.Run("above max is rejected", func(t *testing.T) {
		fake := &fakeUserSearchServer{}
		svc := newSearchTestService(t, fake)

		_, err := svc.SearchUsers(t.Context(), "ada", &SearchUsersOptions{PageSize: tooLarge})
		require.ErrorIs(t, err, ErrInvalidPageSize)
		_, err = svc.SearchOrganizationUsers(t.Context(), "org_1", "ada", &SearchUsersOptions{PageSize: tooLarge})
		require.ErrorIs(t, err, ErrInvalidPageSize)
		assert.Zero(t, fake.callCount())
	})
}

// TestSearchUsers_ServerErrorsReturnedAsConnectErrors proves server errors
// reach the caller unchanged, so connect.CodeOf and errors.As keep working.
func TestSearchUsers_ServerErrorsReturnedAsConnectErrors(t *testing.T) {
	fake := &fakeUserSearchServer{
		err: connect.NewError(connect.CodeInvalidArgument, errors.New("query must be at least 3 characters")),
	}
	svc := newSearchTestService(t, fake)

	resp, err := svc.SearchUsers(t.Context(), "ab", nil)
	assert.Nil(t, resp)
	require.Error(t, err)
	var connectErr *connect.Error
	require.ErrorAs(t, err, &connectErr)
	assert.Equal(t, connect.CodeInvalidArgument, connectErr.Code())

	orgResp, err := svc.SearchOrganizationUsers(t.Context(), "not-an-org", "ada", nil)
	assert.Nil(t, orgResp)
	assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
}
