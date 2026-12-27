package application_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"awesomeProject/internal/application"
	"awesomeProject/internal/domain/event"
	"awesomeProject/internal/domain/hosting"
	"awesomeProject/internal/domain/shared"
	"awesomeProject/internal/infrastructure/memory"
)

type fakeClock struct{ now time.Time }

func (c *fakeClock) Now() time.Time { return c.now }

type plainHasher struct{}

func (plainHasher) Hash(p string) (string, error) { return "hashed:" + p, nil }
func (plainHasher) Compare(h, p string) error {
	if h != "hashed:"+p {
		return errors.New("mismatch")
	}
	return nil
}

type fakeTokens struct{}

func (fakeTokens) Issue(id shared.ID) (string, time.Time, error) {
	return "token-" + id.String(), time.Time{}, nil
}

type nopPublisher struct{}

func (nopPublisher) Publish(context.Context, ...shared.DomainEvent) {}

type testApp struct {
	ctx      context.Context
	clock    *fakeClock
	auth     *application.AuthService
	profiles *application.ProfileService
	hosting  *application.HostingService
	events   *application.EventService
	matching *application.MatchingService
	adminID  shared.ID
}

func newTestApp(t *testing.T) *testApp {
	t.Helper()
	clock := &fakeClock{now: time.Date(2026, 12, 26, 18, 0, 0, 0, time.UTC)}
	users := memory.NewUserRepository()
	events := memory.NewEventRepository()
	pub := nopPublisher{}
	a := &testApp{
		ctx:      context.Background(),
		clock:    clock,
		auth:     application.NewAuthService(users, plainHasher{}, fakeTokens{}, clock, pub),
		profiles: application.NewProfileService(users, clock, pub),
		hosting:  application.NewHostingService(users, memory.NewHostApplicationRepository(), clock, pub),
		events:   application.NewEventService(users, events, clock, pub),
		matching: application.NewMatchingService(users, events, memory.NewSwipeRepository(), memory.NewMatchRepository(), clock, pub),
	}
	adminID, err := a.auth.EnsureAdmin(a.ctx, "admin@test.local", "admin12345")
	if err != nil {
		t.Fatalf("ensure admin: %v", err)
	}
	a.adminID = adminID
	return a
}

func (a *testApp) member(t *testing.T, email, gender string, interestedIn []string, intentions ...string) shared.ID {
	t.Helper()
	res, err := a.auth.Register(a.ctx, application.Credentials{Email: email, Password: "password123"})
	if err != nil {
		t.Fatalf("register %s: %v", email, err)
	}
	id := shared.ID(res.User.ID)
	_, err = a.profiles.SaveProfile(a.ctx, id, application.ProfileInput{
		DisplayName:  email[:3],
		BirthDate:    "1996-04-12",
		Gender:       gender,
		InterestedIn: interestedIn,
		Intentions:   intentions,
	})
	if err != nil {
		t.Fatalf("onboard %s: %v", email, err)
	}
	return id
}

func (a *testApp) event(t *testing.T, title string, startsAt time.Time, attendees ...shared.ID) shared.ID {
	t.Helper()
	ev, err := a.events.Create(a.ctx, a.adminID, application.CreateEventInput{
		Title: title, Band: "The Midnight Owls", StartsAt: startsAt, Venue: "The Roxy", City: "Los Angeles",
	})
	if err != nil {
		t.Fatalf("create event: %v", err)
	}
	for _, id := range attendees {
		if _, err := a.events.Join(a.ctx, id, shared.ID(ev.ID)); err != nil {
			t.Fatalf("join event: %v", err)
		}
	}
	return shared.ID(ev.ID)
}

func (a *testApp) swipe(t *testing.T, swiper, eventID, target shared.ID, direction string) application.SwipeResult {
	t.Helper()
	res, err := a.matching.Swipe(a.ctx, swiper, eventID, application.SwipeInput{TargetID: target.String(), Direction: direction})
	if err != nil {
		t.Fatalf("swipe %s: %v", direction, err)
	}
	return res
}

func (a *testApp) poolIDs(t *testing.T, viewer, eventID shared.ID) []shared.ID {
	t.Helper()
	pool, err := a.matching.Pool(a.ctx, viewer, eventID)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	ids := make([]shared.ID, 0, len(pool))
	for _, p := range pool {
		ids = append(ids, shared.ID(p.ID))
	}
	return ids
}

func TestMatchesAreCrossEvent(t *testing.T) {
	a := newTestApp(t)
	alex := a.member(t, "alex@test.local", "woman", []string{"man"}, "dating")
	lucas := a.member(t, "lucas@test.local", "man", []string{"woman"}, "dating", "casual")
	concert := a.event(t, "Friday Night Live", a.clock.now.AddDate(0, 0, 2), alex, lucas)
	festival := a.event(t, "Synthwave Sunset", a.clock.now.AddDate(0, 0, 9), alex, lucas)

	if res := a.swipe(t, lucas, concert, alex, "like"); res.Matched {
		t.Fatal("a single like must not create a match")
	}
	if !slices.Contains(a.poolIDs(t, alex, festival), lucas) {
		t.Fatal("lucas should be in alex's pool at the festival")
	}

	res := a.swipe(t, alex, festival, lucas, "like")
	if !res.Matched || res.Match == nil {
		t.Fatal("a like back at another event must create a match")
	}
	if res.Match.EventID != festival.String() || res.Match.Partner.ID != lucas.String() {
		t.Fatalf("unexpected match: %+v", res.Match)
	}

	for _, id := range []shared.ID{alex, lucas} {
		matches, err := a.matching.Matches(a.ctx, id)
		if err != nil || len(matches) != 1 {
			t.Fatalf("matches = %v (err %v), want exactly 1", matches, err)
		}
	}
	if slices.Contains(a.poolIDs(t, lucas, festival), alex) {
		t.Fatal("matched people must leave each other's pool")
	}
}

func TestDislikesAreCrossEventAndExpireAfterOneMonth(t *testing.T) {
	a := newTestApp(t)
	alex := a.member(t, "alex@test.local", "woman", []string{"man", "trans_man"}, "friendship", "dating")
	noah := a.member(t, "noah@test.local", "trans_man", []string{"woman"}, "dating")
	concert := a.event(t, "Friday Night Live", a.clock.now.AddDate(0, 0, 2), alex, noah)
	festival := a.event(t, "Summer Festival", a.clock.now.AddDate(0, 2, 0), alex, noah)

	res := a.swipe(t, alex, concert, noah, "dislike")
	if res.ReturnsToPoolAt == nil || !res.ReturnsToPoolAt.Equal(a.clock.now.AddDate(0, 1, 0)) {
		t.Fatalf("ReturnsToPoolAt = %v, want one month from now", res.ReturnsToPoolAt)
	}
	if slices.Contains(a.poolIDs(t, alex, festival), noah) {
		t.Fatal("a dislike must hide the person at every event")
	}

	a.clock.now = res.ReturnsToPoolAt.Add(-time.Second)
	if slices.Contains(a.poolIDs(t, alex, festival), noah) {
		t.Fatal("the person must stay hidden until the month is over")
	}

	a.clock.now = *res.ReturnsToPoolAt
	if !slices.Contains(a.poolIDs(t, alex, festival), noah) {
		t.Fatal("after one month the person must return to the pool")
	}
	a.swipe(t, alex, festival, noah, "like")
}

func TestPoolRespectsGenderPreferences(t *testing.T) {
	a := newTestApp(t)
	alex := a.member(t, "alex@test.local", "woman", []string{"man"}, "dating")
	lucas := a.member(t, "lucas@test.local", "man", []string{"woman"}, "dating")
	ethan := a.member(t, "ethan@test.local", "man", []string{"man"}, "dating")
	sofia := a.member(t, "sofia@test.local", "woman", []string{"man", "woman"}, "dating")
	diego := a.member(t, "diego@test.local", "man", []string{"woman"}, "friendship")
	concert := a.event(t, "Friday Night Live", a.clock.now.AddDate(0, 0, 2), alex, lucas, ethan, sofia, diego)

	got := a.poolIDs(t, alex, concert)
	if !slices.Equal(got, []shared.ID{lucas}) {
		t.Fatalf("alex's pool = %v, want only lucas (ethan likes men, alex is not into women, diego wants friendship)", got)
	}
}

func TestHostApplicationFlow(t *testing.T) {
	a := newTestApp(t)
	nina := a.member(t, "nina@test.local", "woman", []string{"man"}, "friendship")
	in := application.CreateEventInput{
		Title: "Indie Night", Band: "Neon Coast", StartsAt: a.clock.now.AddDate(0, 0, 3), Venue: "The Roxy", City: "Los Angeles",
	}

	if _, err := a.events.Create(a.ctx, nina, in); !errors.Is(err, event.ErrHostingNotAllowed) {
		t.Fatalf("regular users must not create events, err = %v", err)
	}

	app, err := a.hosting.Apply(a.ctx, nina, application.HostApplicationInput{Motivation: "I run a monthly indie night downtown."})
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if _, err := a.hosting.Apply(a.ctx, nina, application.HostApplicationInput{Motivation: "Please, I really want to host events."}); !errors.Is(err, hosting.ErrPendingApplicationExists) {
		t.Fatalf("second pending application: err = %v", err)
	}
	if _, err := a.hosting.List(a.ctx, nina, "pending"); !errors.Is(err, application.ErrAdminOnly) {
		t.Fatalf("non admins must not review applications, err = %v", err)
	}

	reviewed, err := a.hosting.Approve(a.ctx, a.adminID, shared.ID(app.ID), application.ReviewInput{Note: "Welcome!"})
	if err != nil || reviewed.Status != "approved" {
		t.Fatalf("approve: %+v, %v", reviewed, err)
	}
	me, _ := a.profiles.Me(a.ctx, nina)
	if me.Role != "host" {
		t.Fatalf("role = %s, want host", me.Role)
	}
	if _, err := a.events.Create(a.ctx, nina, in); err != nil {
		t.Fatalf("hosts must be able to create events: %v", err)
	}
}
