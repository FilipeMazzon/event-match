package matching_test

import (
	"errors"
	"testing"
	"time"

	"awesomeProject/internal/domain/event"
	"awesomeProject/internal/domain/matching"
	"awesomeProject/internal/domain/shared"
	"awesomeProject/internal/domain/user"
)

var now = time.Date(2026, 12, 26, 20, 0, 0, 0, time.UTC)

func newProfile(t *testing.T, gender user.Gender, interestedIn []user.Gender, intentions []user.Intention) user.Profile {
	t.Helper()
	p, err := user.NewProfile(user.ProfileData{
		DisplayName:  "Someone",
		BirthDate:    now.AddDate(-25, 0, 0),
		Gender:       gender,
		InterestedIn: interestedIn,
		Intentions:   intentions,
	}, now)
	if err != nil {
		t.Fatalf("new profile: %v", err)
	}
	return p
}

func newUser(t *testing.T, gender user.Gender, interestedIn []user.Gender, intentions ...user.Intention) *user.User {
	t.Helper()
	id := shared.NewID()
	email, err := user.NewEmail(id.String() + "@test.local")
	if err != nil {
		t.Fatalf("email: %v", err)
	}
	u, err := user.Register(id, email, "hash", now)
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	u.UpdateProfile(newProfile(t, gender, interestedIn, intentions), now)
	return u
}

func newEvent(t *testing.T, startsAt time.Time, attendees ...*user.User) *event.Event {
	t.Helper()
	loc, err := event.NewLocation("The Roxy", "", "Los Angeles")
	if err != nil {
		t.Fatalf("location: %v", err)
	}
	e, err := event.Schedule(shared.NewID(), shared.NewID(), event.Details{
		Title: "Concert", Band: "The Midnight Owls", Location: loc, StartsAt: startsAt,
	}, now)
	if err != nil {
		t.Fatalf("schedule: %v", err)
	}
	for _, a := range attendees {
		if err := e.Join(a.ID(), now); err != nil {
			t.Fatalf("join: %v", err)
		}
	}
	return e
}

func TestCompatible(t *testing.T) {
	man, woman, transMan, transWoman := user.GenderMan, user.GenderWoman, user.GenderTransMan, user.GenderTransWoman
	dating, friendship, casual := user.IntentionDating, user.IntentionFriendship, user.IntentionCasual

	tests := []struct {
		name string
		a, b user.Profile
		want bool
	}{
		{
			name: "mutual interest and shared intention",
			a:    newProfile(t, woman, []user.Gender{man}, []user.Intention{dating}),
			b:    newProfile(t, man, []user.Gender{woman}, []user.Intention{dating, casual}),
			want: true,
		},
		{
			name: "interest is one-sided",
			a:    newProfile(t, woman, []user.Gender{man}, []user.Intention{dating}),
			b:    newProfile(t, man, []user.Gender{man}, []user.Intention{dating}),
			want: false,
		},
		{
			name: "nothing in common to look for",
			a:    newProfile(t, woman, []user.Gender{man}, []user.Intention{friendship}),
			b:    newProfile(t, man, []user.Gender{woman}, []user.Intention{casual}),
			want: false,
		},
		{
			name: "trans woman and trans man",
			a:    newProfile(t, transWoman, []user.Gender{transMan, man}, []user.Intention{dating}),
			b:    newProfile(t, transMan, []user.Gender{transWoman}, []user.Intention{dating}),
			want: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := matching.Compatible(tt.a, tt.b); got != tt.want {
				t.Errorf("Compatible(a, b) = %v, want %v", got, tt.want)
			}
			if got := matching.Compatible(tt.b, tt.a); got != tt.want {
				t.Errorf("Compatible(b, a) = %v, want %v (must be symmetric)", got, tt.want)
			}
		})
	}
}

func TestDislikeIsCrossEventAndReturnsToPoolAfterOneMonth(t *testing.T) {
	alex := newUser(t, user.GenderWoman, []user.Gender{user.GenderMan}, user.IntentionDating)
	lucas := newUser(t, user.GenderMan, []user.Gender{user.GenderWoman}, user.IntentionDating)
	concert := newEvent(t, now.AddDate(0, 2, 0), alex, lucas)
	festival := newEvent(t, now.AddDate(0, 3, 0), alex, lucas)

	dislike, err := matching.Decide(concert, alex, lucas, nil, matching.Dislike, now)
	if err != nil {
		t.Fatalf("dislike: %v", err)
	}
	if want := now.AddDate(0, 1, 0); !dislike.ReturnsToPoolAt().Equal(want) {
		t.Fatalf("ReturnsToPoolAt = %v, want %v", dislike.ReturnsToPoolAt(), want)
	}

	almostAMonth := now.AddDate(0, 1, 0).Add(-time.Minute)
	if matching.InPool(festival, alex, lucas, &dislike, false, almostAMonth) {
		t.Fatal("a disliked person must stay out of the pool at every event during the cooldown")
	}
	if _, err := matching.Decide(festival, alex, lucas, &dislike, matching.Like, almostAMonth); !errors.Is(err, matching.ErrAlreadySwiped) {
		t.Fatalf("swiping again during the cooldown: err = %v, want ErrAlreadySwiped", err)
	}

	oneMonthLater := now.AddDate(0, 1, 0)
	if !matching.InPool(festival, alex, lucas, &dislike, false, oneMonthLater) {
		t.Fatal("a disliked person must return to the pool after one month")
	}
	if _, err := matching.Decide(festival, alex, lucas, &dislike, matching.Like, oneMonthLater); err != nil {
		t.Fatalf("swiping again after the cooldown: %v", err)
	}
}

func TestLikesNeverReturnToPool(t *testing.T) {
	alex := newUser(t, user.GenderWoman, []user.Gender{user.GenderMan}, user.IntentionDating)
	lucas := newUser(t, user.GenderMan, []user.Gender{user.GenderWoman}, user.IntentionDating)
	concert := newEvent(t, now.AddDate(0, 0, 1), alex, lucas)
	festival := newEvent(t, now.AddDate(0, 6, 0), alex, lucas)

	like, err := matching.Decide(concert, alex, lucas, nil, matching.Like, now)
	if err != nil {
		t.Fatalf("like: %v", err)
	}
	if matching.InPool(festival, alex, lucas, &like, false, now.AddDate(0, 5, 0)) {
		t.Fatal("a liked person must never come back to the pool")
	}
}

func TestMutualLikeAcrossDifferentEvents(t *testing.T) {
	alex := newUser(t, user.GenderWoman, []user.Gender{user.GenderMan}, user.IntentionDating)
	lucas := newUser(t, user.GenderMan, []user.Gender{user.GenderWoman}, user.IntentionDating)
	concert := newEvent(t, now.AddDate(0, 0, 1), alex, lucas)
	festival := newEvent(t, now.AddDate(0, 0, 7), alex, lucas)

	lucasLikesAlex, err := matching.Decide(concert, lucas, alex, nil, matching.Like, now)
	if err != nil {
		t.Fatalf("lucas likes alex: %v", err)
	}
	alexLikesLucas, err := matching.Decide(festival, alex, lucas, nil, matching.Like, now.Add(time.Hour))
	if err != nil {
		t.Fatalf("alex likes lucas: %v", err)
	}
	if !matching.IsMutualLike(alexLikesLucas, lucasLikesAlex) {
		t.Fatal("likes at different events must form a match")
	}
}

func TestDecideRules(t *testing.T) {
	alex := newUser(t, user.GenderWoman, []user.Gender{user.GenderMan}, user.IntentionDating)
	lucas := newUser(t, user.GenderMan, []user.Gender{user.GenderWoman}, user.IntentionDating)
	ethan := newUser(t, user.GenderMan, []user.Gender{user.GenderMan}, user.IntentionDating)

	t.Run("both must attend the event", func(t *testing.T) {
		concert := newEvent(t, now.AddDate(0, 0, 1), alex)
		if _, err := matching.Decide(concert, alex, lucas, nil, matching.Like, now); !errors.Is(err, matching.ErrNotAttending) {
			t.Fatalf("err = %v, want ErrNotAttending", err)
		}
	})
	t.Run("swiping closes 24h after the event starts", func(t *testing.T) {
		concert := newEvent(t, now.Add(time.Hour), alex, lucas)
		closed := now.Add(time.Hour + event.SwipeWindowAfterStart)
		if _, err := matching.Decide(concert, alex, lucas, nil, matching.Like, closed); !errors.Is(err, matching.ErrSwipingClosed) {
			t.Fatalf("err = %v, want ErrSwipingClosed", err)
		}
	})
	t.Run("people must be compatible", func(t *testing.T) {
		concert := newEvent(t, now.AddDate(0, 0, 1), alex, ethan)
		if _, err := matching.Decide(concert, alex, ethan, nil, matching.Like, now); !errors.Is(err, matching.ErrNotCompatible) {
			t.Fatalf("err = %v, want ErrNotCompatible", err)
		}
	})
	t.Run("cannot swipe yourself", func(t *testing.T) {
		concert := newEvent(t, now.AddDate(0, 0, 1), alex)
		if _, err := matching.Decide(concert, alex, alex, nil, matching.Like, now); !errors.Is(err, matching.ErrSelfSwipe) {
			t.Fatalf("err = %v, want ErrSelfSwipe", err)
		}
	})
}
