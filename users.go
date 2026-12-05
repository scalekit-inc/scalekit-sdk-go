package scalekit

import (
	"context"
	"math"

	usersv1 "github.com/scalekit-inc/scalekit-sdk-go/v2/pkg/grpc/scalekit/v1/users"
	"github.com/scalekit-inc/scalekit-sdk-go/v2/pkg/grpc/scalekit/v1/users/usersconnect"
)

// Type aliases for response types
type (
	CreateUserAndMembershipResponse = usersv1.CreateUserAndMembershipResponse
	UpdateUserResponse              = usersv1.UpdateUserResponse
	GetUserResponse                 = usersv1.GetUserResponse
	ListOrganizationUsersResponse   = usersv1.ListOrganizationUsersResponse
	ListUsersResponse               = usersv1.ListUsersResponse
	CreateMembershipResponse        = usersv1.CreateMembershipResponse
	UpdateMembershipResponse        = usersv1.UpdateMembershipResponse
	ListUserRolesResponse           = usersv1.ListUserRolesResponse
	ListUserPermissionsResponse     = usersv1.ListUserPermissionsResponse
	// SearchUsersResponse is the response of UserService.SearchUsers.
	SearchUsersResponse = usersv1.SearchUsersResponse
	// SearchOrganizationUsersResponse is the response of UserService.SearchOrganizationUsers.
	SearchOrganizationUsersResponse = usersv1.SearchOrganizationUsersResponse
)

// ListUsersOptions represents optional parameters for listing users
type ListUsersOptions struct {
	PageSize  uint32
	PageToken string
}

// SearchUsersOptions holds the optional parameters of SearchUsers and
// SearchOrganizationUsers. A nil *SearchUsersOptions and the zero value both
// mean "first page, server default page size".
type SearchUsersOptions struct {
	// PageSize is the maximum number of users to return. Zero uses the server
	// default (10). The server accepts at most 30 and rejects larger values
	// with an InvalidArgument error. Negative values, and values above the
	// uint32 range of the wire type, return ErrInvalidPageSize before any
	// request is sent.
	PageSize int
	// PageToken is the NextPageToken or PrevPageToken of a previous response
	// to the same search. Empty requests the first page.
	PageToken string
}

// UserService manages users and their organization memberships.
//
// UserService is exported for consumption and for mocking via embedding;
// methods may be added to it in minor releases, so implementations outside
// this module should embed the interface rather than implement every method.
type UserService interface {
	CreateUserAndMembership(ctx context.Context, organizationId string, user *usersv1.CreateUser, sendInvitationEmail bool) (*CreateUserAndMembershipResponse, error)
	UpdateUser(ctx context.Context, userId string, updateUser *usersv1.UpdateUser) (*UpdateUserResponse, error)
	GetUser(ctx context.Context, userId string) (*GetUserResponse, error)
	GetUserByExternalId(ctx context.Context, externalId string) (*GetUserResponse, error)
	UpdateUserByExternalId(ctx context.Context, externalId string, updateUser *usersv1.UpdateUser) (*UpdateUserResponse, error)
	DeleteUserByExternalId(ctx context.Context, externalId string) error
	ListUsers(ctx context.Context, options *ListUsersOptions) (*ListUsersResponse, error)
	ListOrganizationUsers(ctx context.Context, organizationId string, options *ListUsersOptions) (*ListOrganizationUsersResponse, error)
	DeleteUser(ctx context.Context, userId string) error
	CreateMembership(ctx context.Context, organizationId string, userId string, membership *usersv1.CreateMembership, sendInvitationEmail bool) (*CreateMembershipResponse, error)
	UpdateMembership(ctx context.Context, organizationId string, userId string, membership *usersv1.UpdateMembership) (*UpdateMembershipResponse, error)
	DeleteMembership(ctx context.Context, organizationId string, userId string, cascade bool) error
	CreateMembershipByExternalId(ctx context.Context, organizationId string, externalId string, membership *usersv1.CreateMembership, sendInvitationEmail bool) (*CreateMembershipResponse, error)
	UpdateMembershipByExternalId(ctx context.Context, organizationId string, externalId string, membership *usersv1.UpdateMembership) (*UpdateMembershipResponse, error)
	DeleteMembershipByExternalId(ctx context.Context, organizationId string, externalId string, cascade bool) error
	ResendInvite(ctx context.Context, organizationId string, userId string) (*usersv1.ResendInviteResponse, error)
	ListUserRoles(ctx context.Context, organizationId string, userId string) (*ListUserRolesResponse, error)
	ListUserPermissions(ctx context.Context, organizationId string, userId string) (*ListUserPermissionsResponse, error)

	// SearchUsers searches the users of the environment, newest first.
	//
	// When query is a complete user ID (usr_...), only that user matches.
	// Otherwise a user matches when its external ID equals query exactly
	// (case-sensitive) or its email contains query (case-insensitive).
	// A search with no match returns an empty Users list, not an error.
	//
	// query is required: an empty query returns ErrQueryRequired before any
	// request is sent. The server requires 3 to 100 characters and returns a
	// *connect.Error with connect.CodeInvalidArgument otherwise. options may
	// be nil; see SearchUsersOptions for paging.
	SearchUsers(ctx context.Context, query string, options *SearchUsersOptions) (*SearchUsersResponse, error)

	// SearchOrganizationUsers searches the members of one organization,
	// newest first, with the same matching rules as SearchUsers.
	//
	// organizationID and query are required: an empty organizationID returns
	// ErrOrganizationIdRequired and an empty query returns ErrQueryRequired,
	// both before any request is sent. A malformed organization ID or a query
	// outside 3 to 100 characters returns a *connect.Error with
	// connect.CodeInvalidArgument. An organization that does not exist
	// returns an empty Users list, not a NotFound error. options may be nil;
	// see SearchUsersOptions for paging.
	SearchOrganizationUsers(ctx context.Context, organizationID string, query string, options *SearchUsersOptions) (*SearchOrganizationUsersResponse, error)
}

// Compile-time check that userService implements UserService.
var _ UserService = (*userService)(nil)

type userService struct {
	coreClient *coreClient
	client     usersconnect.UserServiceClient
}

// newUserClient creates a new user client
func newUserClient(coreClient *coreClient) UserService {
	return &userService{
		coreClient: coreClient,
		client:     newConnectClient(coreClient, usersconnect.NewUserServiceClient),
	}
}

// CreateUserAndMembership creates a new user with membership in the organization
func (u *userService) CreateUserAndMembership(ctx context.Context, organizationId string, user *usersv1.CreateUser, sendInvitationEmail bool) (*CreateUserAndMembershipResponse, error) {
	return newConnectExecuter(
		u.coreClient,
		u.client.CreateUserAndMembership,
		&usersv1.CreateUserAndMembershipRequest{
			OrganizationId:      organizationId,
			User:                user,
			SendInvitationEmail: &sendInvitationEmail,
		},
	).exec(ctx)
}

// UpdateUser updates an existing user
func (u *userService) UpdateUser(ctx context.Context, userId string, updateUser *usersv1.UpdateUser) (*UpdateUserResponse, error) {
	request := &usersv1.UpdateUserRequest{
		User: updateUser,
	}
	request.Identities = &usersv1.UpdateUserRequest_Id{Id: userId}

	return newConnectExecuter(
		u.coreClient,
		u.client.UpdateUser,
		request,
	).exec(ctx)
}

// GetUser retrieves a user by ID
func (u *userService) GetUser(ctx context.Context, userId string) (*GetUserResponse, error) {
	request := &usersv1.GetUserRequest{}
	request.Identities = &usersv1.GetUserRequest_Id{Id: userId}

	return newConnectExecuter(
		u.coreClient,
		u.client.GetUser,
		request,
	).exec(ctx)
}

// GetUserByExternalId retrieves a user by their external ID
func (u *userService) GetUserByExternalId(ctx context.Context, externalId string) (*GetUserResponse, error) {
	request := &usersv1.GetUserRequest{}
	request.Identities = &usersv1.GetUserRequest_ExternalId{ExternalId: externalId}

	return newConnectExecuter(
		u.coreClient,
		u.client.GetUser,
		request,
	).exec(ctx)
}

// UpdateUserByExternalId updates an existing user identified by their external ID
func (u *userService) UpdateUserByExternalId(ctx context.Context, externalId string, updateUser *usersv1.UpdateUser) (*UpdateUserResponse, error) {
	request := &usersv1.UpdateUserRequest{
		User: updateUser,
	}
	request.Identities = &usersv1.UpdateUserRequest_ExternalId{ExternalId: externalId}

	return newConnectExecuter(
		u.coreClient,
		u.client.UpdateUser,
		request,
	).exec(ctx)
}

// DeleteUserByExternalId deletes a user identified by their external ID
func (u *userService) DeleteUserByExternalId(ctx context.Context, externalId string) error {
	request := &usersv1.DeleteUserRequest{}
	request.Identities = &usersv1.DeleteUserRequest_ExternalId{ExternalId: externalId}

	_, err := newConnectExecuter(
		u.coreClient,
		u.client.DeleteUser,
		request,
	).exec(ctx)
	return err
}

// ListUsers retrieves all users across the environment with optional pagination.
// Pass nil options to use server defaults.
func (u *userService) ListUsers(ctx context.Context, options *ListUsersOptions) (*ListUsersResponse, error) {
	request := &usersv1.ListUsersRequest{}
	if options != nil {
		request.PageSize = options.PageSize
		request.PageToken = options.PageToken
	}

	return newConnectExecuter(
		u.coreClient,
		u.client.ListUsers,
		request,
	).exec(ctx)
}

// ListOrganizationUsers retrieves a list of users in the organization
func (u *userService) ListOrganizationUsers(ctx context.Context, organizationId string, options *ListUsersOptions) (*ListOrganizationUsersResponse, error) {
	request := &usersv1.ListOrganizationUsersRequest{
		OrganizationId: organizationId,
	}
	if options != nil {
		request.PageSize = options.PageSize
		request.PageToken = options.PageToken
	}

	return newConnectExecuter(
		u.coreClient,
		u.client.ListOrganizationUsers,
		request,
	).exec(ctx)
}

// DeleteUser deletes a user
func (u *userService) DeleteUser(ctx context.Context, userId string) error {
	request := &usersv1.DeleteUserRequest{}
	request.Identities = &usersv1.DeleteUserRequest_Id{Id: userId}

	_, err := newConnectExecuter(
		u.coreClient,
		u.client.DeleteUser,
		request,
	).exec(ctx)
	return err
}

// CreateMembership creates a membership for a user in an organization
func (u *userService) CreateMembership(ctx context.Context, organizationId string, userId string, membership *usersv1.CreateMembership, sendInvitationEmail bool) (*CreateMembershipResponse, error) {
	request := &usersv1.CreateMembershipRequest{
		OrganizationId:      organizationId,
		Membership:          membership,
		SendInvitationEmail: &sendInvitationEmail,
	}
	request.Identities = &usersv1.CreateMembershipRequest_Id{Id: userId}

	return newConnectExecuter(
		u.coreClient,
		u.client.CreateMembership,
		request,
	).exec(ctx)
}

// UpdateMembership updates a user's membership in an organization
func (u *userService) UpdateMembership(ctx context.Context, organizationId string, userId string, membership *usersv1.UpdateMembership) (*UpdateMembershipResponse, error) {
	request := &usersv1.UpdateMembershipRequest{
		OrganizationId: organizationId,
		Membership:     membership,
	}
	request.Identities = &usersv1.UpdateMembershipRequest_Id{Id: userId}

	return newConnectExecuter(
		u.coreClient,
		u.client.UpdateMembership,
		request,
	).exec(ctx)
}

// DeleteMembership deletes a user's membership from an organization.
// cascade, when true, also removes the user from any sub-organizations or nested groups
// within the organization. Pass false to remove only the direct membership.
func (u *userService) DeleteMembership(ctx context.Context, organizationId string, userId string, cascade bool) error {
	request := &usersv1.DeleteMembershipRequest{
		OrganizationId: organizationId,
		Cascade:        &cascade,
	}
	request.Identities = &usersv1.DeleteMembershipRequest_Id{Id: userId}

	_, err := newConnectExecuter(
		u.coreClient,
		u.client.DeleteMembership,
		request,
	).exec(ctx)
	return err
}

// CreateMembershipByExternalId creates a membership for a user (identified by external ID) in an organization
func (u *userService) CreateMembershipByExternalId(ctx context.Context, organizationId string, externalId string, membership *usersv1.CreateMembership, sendInvitationEmail bool) (*CreateMembershipResponse, error) {
	request := &usersv1.CreateMembershipRequest{
		OrganizationId:      organizationId,
		Membership:          membership,
		SendInvitationEmail: &sendInvitationEmail,
	}
	request.Identities = &usersv1.CreateMembershipRequest_ExternalId{ExternalId: externalId}

	return newConnectExecuter(
		u.coreClient,
		u.client.CreateMembership,
		request,
	).exec(ctx)
}

// UpdateMembershipByExternalId updates a user's membership (identified by external ID) in an organization
func (u *userService) UpdateMembershipByExternalId(ctx context.Context, organizationId string, externalId string, membership *usersv1.UpdateMembership) (*UpdateMembershipResponse, error) {
	request := &usersv1.UpdateMembershipRequest{
		OrganizationId: organizationId,
		Membership:     membership,
	}
	request.Identities = &usersv1.UpdateMembershipRequest_ExternalId{ExternalId: externalId}

	return newConnectExecuter(
		u.coreClient,
		u.client.UpdateMembership,
		request,
	).exec(ctx)
}

// DeleteMembershipByExternalId deletes a user's membership (identified by external ID) from an organization.
// cascade, when true, also removes the user from any sub-organizations or nested groups
// within the organization. Pass false to remove only the direct membership.
func (u *userService) DeleteMembershipByExternalId(ctx context.Context, organizationId string, externalId string, cascade bool) error {
	request := &usersv1.DeleteMembershipRequest{
		OrganizationId: organizationId,
		Cascade:        &cascade,
	}
	request.Identities = &usersv1.DeleteMembershipRequest_ExternalId{ExternalId: externalId}

	_, err := newConnectExecuter(
		u.coreClient,
		u.client.DeleteMembership,
		request,
	).exec(ctx)
	return err
}

// ResendInvite resends an invitation email to a user who has a pending invitation
func (u *userService) ResendInvite(ctx context.Context, organizationId string, userId string) (*usersv1.ResendInviteResponse, error) {
	request := &usersv1.ResendInviteRequest{
		OrganizationId: organizationId,
		Id:             userId,
	}

	return newConnectExecuter(
		u.coreClient,
		u.client.ResendInvite,
		request,
	).exec(ctx)
}

// ListUserRoles returns all roles assigned to the specified user within the given organization
func (u *userService) ListUserRoles(ctx context.Context, organizationId string, userId string) (*ListUserRolesResponse, error) {
	return newConnectExecuter(
		u.coreClient,
		u.client.ListUserRoles,
		&usersv1.ListUserRolesRequest{
			OrganizationId: organizationId,
			UserId:         userId,
		},
	).exec(ctx)
}

// ListUserPermissions returns all permissions granted to the specified user within the given organization
func (u *userService) ListUserPermissions(ctx context.Context, organizationId string, userId string) (*ListUserPermissionsResponse, error) {
	return newConnectExecuter(
		u.coreClient,
		u.client.ListUserPermissions,
		&usersv1.ListUserPermissionsRequest{
			OrganizationId: organizationId,
			UserId:         userId,
		},
	).exec(ctx)
}

// SearchUsers searches the users of the environment. See UserService.SearchUsers.
func (u *userService) SearchUsers(ctx context.Context, query string, options *SearchUsersOptions) (*SearchUsersResponse, error) {
	if query == "" {
		return nil, ErrQueryRequired
	}
	request := &usersv1.SearchUsersRequest{Query: query}
	if options != nil {
		pageSize, err := wirePageSize(options.PageSize)
		if err != nil {
			return nil, err
		}
		request.PageSize = pageSize
		request.PageToken = options.PageToken
	}

	return newConnectExecuter(
		u.coreClient,
		u.client.SearchUsers,
		request,
	).exec(ctx)
}

// SearchOrganizationUsers searches the members of an organization. See
// UserService.SearchOrganizationUsers.
func (u *userService) SearchOrganizationUsers(ctx context.Context, organizationID string, query string, options *SearchUsersOptions) (*SearchOrganizationUsersResponse, error) {
	if organizationID == "" {
		return nil, ErrOrganizationIdRequired
	}
	if query == "" {
		return nil, ErrQueryRequired
	}
	request := &usersv1.SearchOrganizationUsersRequest{
		OrganizationId: organizationID,
		Query:          query,
	}
	if options != nil {
		pageSize, err := wirePageSize(options.PageSize)
		if err != nil {
			return nil, err
		}
		request.PageSize = pageSize
		request.PageToken = options.PageToken
	}

	return newConnectExecuter(
		u.coreClient,
		u.client.SearchOrganizationUsers,
		request,
	).exec(ctx)
}

// wirePageSize converts an SDK page size to the uint32 the API carries,
// returning ErrInvalidPageSize when the value is negative or does not fit.
// Upper limits below the uint32 range are left to the server.
func wirePageSize(pageSize int) (uint32, error) {
	if pageSize < 0 || uint64(pageSize) > math.MaxUint32 {
		return 0, ErrInvalidPageSize
	}
	return uint32(pageSize), nil
}
