package application

import (
	"context"

	"awesomeProject/internal/domain/hosting"
	"awesomeProject/internal/domain/shared"
	"awesomeProject/internal/domain/user"
)

// HostingService handles host applications: users apply, admins approve or reject.
type HostingService struct {
	users        user.Repository
	applications hosting.Repository
	clock        shared.Clock
	publisher    EventPublisher
}

func NewHostingService(users user.Repository, applications hosting.Repository, clock shared.Clock, publisher EventPublisher) *HostingService {
	return &HostingService{users: users, applications: applications, clock: clock, publisher: publisher}
}

type HostApplicationInput struct {
	Motivation string `json:"motivation"`
}

type ReviewInput struct {
	Note string `json:"note"`
}

// Apply submits a request to become a host.
func (s *HostingService) Apply(ctx context.Context, userID shared.ID, in HostApplicationInput) (HostApplicationView, error) {
	applicant, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return HostApplicationView{}, err
	}
	if err := applicant.EnsureCanApplyForHost(); err != nil {
		return HostApplicationView{}, err
	}
	previous, err := s.applications.ListByUser(ctx, userID)
	if err != nil {
		return HostApplicationView{}, err
	}
	if err := hosting.EnsureCanSubmit(previous); err != nil {
		return HostApplicationView{}, err
	}

	application, err := hosting.Submit(shared.NewID(), userID, in.Motivation, s.clock.Now())
	if err != nil {
		return HostApplicationView{}, err
	}
	if err := s.applications.Add(ctx, application); err != nil {
		return HostApplicationView{}, err
	}
	s.publisher.Publish(ctx, application.PullEvents()...)
	return toHostApplicationView(application, applicant), nil
}

// Mine lists the applications of the current user, newest first.
func (s *HostingService) Mine(ctx context.Context, userID shared.ID) ([]HostApplicationView, error) {
	applicant, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	applications, err := s.applications.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	views := make([]HostApplicationView, 0, len(applications))
	for _, a := range applications {
		views = append(views, toHostApplicationView(a, applicant))
	}
	return views, nil
}

// List returns the applications with the given status (admins only).
func (s *HostingService) List(ctx context.Context, adminID shared.ID, rawStatus string) ([]HostApplicationView, error) {
	if err := s.requireAdmin(ctx, adminID); err != nil {
		return nil, err
	}
	status, err := hosting.ParseStatus(rawStatus)
	if err != nil {
		return nil, err
	}
	applications, err := s.applications.ListByStatus(ctx, status)
	if err != nil {
		return nil, err
	}

	applicantIDs := make([]shared.ID, 0, len(applications))
	for _, a := range applications {
		applicantIDs = append(applicantIDs, a.UserID())
	}
	applicants, err := s.users.FindByIDs(ctx, applicantIDs)
	if err != nil {
		return nil, err
	}
	byID := indexUsers(applicants)

	views := make([]HostApplicationView, 0, len(applications))
	for _, a := range applications {
		views = append(views, toHostApplicationView(a, byID[a.UserID()]))
	}
	return views, nil
}

// Approve accepts the application and promotes the applicant to host (admins only).
func (s *HostingService) Approve(ctx context.Context, adminID, applicationID shared.ID, in ReviewInput) (HostApplicationView, error) {
	if err := s.requireAdmin(ctx, adminID); err != nil {
		return HostApplicationView{}, err
	}
	now := s.clock.Now()

	application, err := s.applications.Update(ctx, applicationID, func(a *hosting.Application) error {
		return a.Approve(adminID, in.Note, now)
	})
	if err != nil {
		return HostApplicationView{}, err
	}
	applicant, err := s.users.Update(ctx, application.UserID(), func(u *user.User) error {
		u.PromoteToHost(now)
		return nil
	})
	if err != nil {
		return HostApplicationView{}, err
	}

	s.publisher.Publish(ctx, application.PullEvents()...)
	s.publisher.Publish(ctx, applicant.PullEvents()...)
	return toHostApplicationView(application, applicant), nil
}

// Reject declines the application (admins only).
func (s *HostingService) Reject(ctx context.Context, adminID, applicationID shared.ID, in ReviewInput) (HostApplicationView, error) {
	if err := s.requireAdmin(ctx, adminID); err != nil {
		return HostApplicationView{}, err
	}
	now := s.clock.Now()

	application, err := s.applications.Update(ctx, applicationID, func(a *hosting.Application) error {
		return a.Reject(adminID, in.Note, now)
	})
	if err != nil {
		return HostApplicationView{}, err
	}
	s.publisher.Publish(ctx, application.PullEvents()...)

	applicant, err := s.users.FindByID(ctx, application.UserID())
	if err != nil {
		return HostApplicationView{}, err
	}
	return toHostApplicationView(application, applicant), nil
}

func (s *HostingService) requireAdmin(ctx context.Context, userID shared.ID) error {
	u, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return err
	}
	if !u.IsAdmin() {
		return ErrAdminOnly
	}
	return nil
}
