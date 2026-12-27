// Package seed loads demo data through the application services (so every business rule applies),
// letting you try the app right away: a host, two events, attendees and a few pending likes.
package seed

import (
	"context"
	"fmt"
	"time"

	"awesomeProject/internal/application"
	"awesomeProject/internal/domain/shared"
)

// DemoPassword is the password of every demo account.
const DemoPassword = "password123"

// DemoLogin is the account to sign in with to try swiping and matching.
const DemoLogin = "alex@eventmatch.local"

type Services struct {
	Auth     *application.AuthService
	Profiles *application.ProfileService
	Hosting  *application.HostingService
	Events   *application.EventService
	Matching *application.MatchingService
}

type person struct {
	email        string
	name         string
	age          int
	gender       string
	interestedIn []string
	intentions   []string
	hobbies      []string
	bio          string
}

var host = person{
	email: "host@eventmatch.local", name: "Nina", age: 34, gender: "woman",
	interestedIn: []string{"man"}, intentions: []string{"friendship"},
	hobbies: []string{"Event planning", "Live music"},
	bio:     "I throw the parties you'll talk about on Monday.",
}

var people = []person{
	{email: DemoLogin, name: "Alex", age: 27, gender: "woman",
		interestedIn: []string{"man", "trans_man"}, intentions: []string{"friendship", "dating", "serious_relationship"},
		hobbies: []string{"Live music", "Vinyl records", "Hiking"},
		bio:     "Front row or nothing. Looking for someone to share setlists with."},
	{email: "lucas@eventmatch.local", name: "Lucas", age: 29, gender: "man",
		interestedIn: []string{"woman"}, intentions: []string{"dating", "casual"},
		hobbies: []string{"Guitar", "Live music", "Surf"},
		bio:     "Will air-guitar the whole solo. You've been warned."},
	{email: "mateo@eventmatch.local", name: "Mateo", age: 31, gender: "man",
		interestedIn: []string{"woman", "trans_woman"}, intentions: []string{"dating", "serious_relationship"},
		hobbies: []string{"Cooking", "Vinyl records", "Cycling"},
		bio:     "I'll cook dinner if you pick the record."},
	{email: "noah@eventmatch.local", name: "Noah", age: 28, gender: "trans_man",
		interestedIn: []string{"woman"}, intentions: []string{"hobbies", "serious_relationship"},
		hobbies: []string{"Board games", "Hiking", "Drums"},
		bio:     "Drummer by night, board game strategist by weekend."},
	{email: "diego@eventmatch.local", name: "Diego", age: 35, gender: "man",
		interestedIn: []string{"woman"}, intentions: []string{"hobbies", "friendship"},
		hobbies: []string{"Drums", "Football", "Craft beer"},
		bio:     "New in town, looking for concert buddies."},
	{email: "sofia@eventmatch.local", name: "Sofia", age: 26, gender: "woman",
		interestedIn: []string{"man", "woman"}, intentions: []string{"friendship", "dating"},
		hobbies: []string{"Photography", "Live music", "Yoga"},
		bio:     "Probably taking photos of the stage instead of watching it."},
	{email: "valentina@eventmatch.local", name: "Valentina", age: 30, gender: "trans_woman",
		interestedIn: []string{"man"}, intentions: []string{"dating", "casual"},
		hobbies: []string{"Dancing", "Fashion", "Live music"},
		bio:     "If the DJ plays it, I'm dancing to it."},
	{email: "ethan@eventmatch.local", name: "Ethan", age: 33, gender: "man",
		interestedIn: []string{"man"}, intentions: []string{"dating"},
		hobbies: []string{"Running", "Jazz"},
		bio:     "Marathon runner who still can't keep up with the drummer."},
	{email: "maya@eventmatch.local", name: "Maya", age: 25, gender: "woman",
		interestedIn: []string{"woman"}, intentions: []string{"friendship", "hobbies"},
		hobbies: []string{"Climbing", "Indie rock"},
		bio:     "Climbing walls on weekdays, mosh pits on weekends."},
}

// Demo creates the demo data. adminID approves the demo host application.
func Demo(ctx context.Context, svc Services, adminID shared.ID, now time.Time) error {
	register := func(p person) (shared.ID, error) {
		res, err := svc.Auth.Register(ctx, application.Credentials{Email: p.email, Password: DemoPassword})
		if err != nil {
			return "", fmt.Errorf("register %s: %w", p.email, err)
		}
		id := shared.ID(res.User.ID)
		_, err = svc.Profiles.SaveProfile(ctx, id, application.ProfileInput{
			DisplayName:  p.name,
			BirthDate:    now.AddDate(-p.age, -3, 0).Format(time.DateOnly),
			Bio:          p.bio,
			Gender:       p.gender,
			InterestedIn: p.interestedIn,
			Intentions:   p.intentions,
			Hobbies:      p.hobbies,
		})
		if err != nil {
			return "", fmt.Errorf("onboard %s: %w", p.email, err)
		}
		return id, nil
	}

	// 1. A user applies to become a host and the admin approves it.
	hostID, err := register(host)
	if err != nil {
		return err
	}
	hostApplication, err := svc.Hosting.Apply(ctx, hostID, application.HostApplicationInput{
		Motivation: "I organize indie concerts every month and want my crowd to meet each other.",
	})
	if err != nil {
		return fmt.Errorf("host application: %w", err)
	}
	if _, err := svc.Hosting.Approve(ctx, adminID, shared.ID(hostApplication.ID), application.ReviewInput{Note: "Welcome aboard!"}); err != nil {
		return fmt.Errorf("approve host: %w", err)
	}

	// 2. The host schedules two events.
	tonight, err := svc.Events.Create(ctx, hostID, application.CreateEventInput{
		Title:       "Friday Night Live",
		Description: "Indie rock night with the best local bands. Doors open one hour earlier.",
		Band:        "The Midnight Owls",
		StartsAt:    now.Add(3 * time.Hour).Truncate(time.Hour),
		Venue:       "The Roxy Club",
		Address:     "123 Sunset Blvd",
		City:        "Los Angeles",
	})
	if err != nil {
		return fmt.Errorf("create event: %w", err)
	}
	nextWeek, err := svc.Events.Create(ctx, hostID, application.CreateEventInput{
		Title:       "Synthwave Sunset",
		Description: "Open-air synthwave show at sunset. Bring your neon.",
		Band:        "Neon Coast",
		StartsAt:    now.AddDate(0, 0, 7).Truncate(time.Hour),
		Venue:       "Santa Monica Pier",
		Address:     "200 Santa Monica Pier",
		City:        "Santa Monica",
	})
	if err != nil {
		return fmt.Errorf("create event: %w", err)
	}

	// 3. People sign up, onboard and say they are going.
	ids := make(map[string]shared.ID, len(people))
	for _, p := range people {
		id, err := register(p)
		if err != nil {
			return err
		}
		ids[p.name] = id
	}
	attendance := map[string][]string{
		tonight.ID:  {"Alex", "Lucas", "Mateo", "Noah", "Diego", "Sofia", "Valentina", "Ethan"},
		nextWeek.ID: {"Alex", "Mateo", "Noah", "Valentina", "Maya"},
	}
	for eventID, names := range attendance {
		for _, name := range names {
			if _, err := svc.Events.Join(ctx, ids[name], shared.ID(eventID)); err != nil {
				return fmt.Errorf("%s joins event: %w", name, err)
			}
		}
	}

	// 4. Pending likes for Alex: Lucas liked her tonight, Mateo liked her at next week's event.
	//    When Alex likes Mateo at tonight's event it is a cross-event match.
	likes := []struct{ from, to, eventID string }{
		{"Lucas", "Alex", tonight.ID},
		{"Mateo", "Alex", nextWeek.ID},
	}
	for _, l := range likes {
		_, err := svc.Matching.Swipe(ctx, ids[l.from], shared.ID(l.eventID), application.SwipeInput{
			TargetID:  ids[l.to].String(),
			Direction: "like",
		})
		if err != nil {
			return fmt.Errorf("%s likes %s: %w", l.from, l.to, err)
		}
	}
	return nil
}
