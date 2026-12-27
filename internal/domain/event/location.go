package event

import (
	"strings"
	"unicode/utf8"
)

// Location is where an event takes place.
type Location struct {
	venue   string
	address string
	city    string
}

// NewLocation validates a location. Venue and city are required, the address is optional.
func NewLocation(venue, address, city string) (Location, error) {
	venue, address, city = strings.TrimSpace(venue), strings.TrimSpace(address), strings.TrimSpace(city)
	if venue == "" || city == "" ||
		utf8.RuneCountInString(venue) > 120 ||
		utf8.RuneCountInString(city) > 120 ||
		utf8.RuneCountInString(address) > 200 {
		return Location{}, ErrInvalidLocation
	}
	return Location{venue: venue, address: address, city: city}, nil
}

func (l Location) Venue() string   { return l.venue }
func (l Location) Address() string { return l.address }
func (l Location) City() string    { return l.city }
func (l Location) IsZero() bool    { return l == Location{} }
