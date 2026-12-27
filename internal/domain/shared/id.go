// Package shared is the shared kernel: tiny building blocks used by every bounded context.
package shared

import "github.com/google/uuid"

// ID is the identity of an entity or aggregate.
type ID string

// NewID generates a new random identity.
func NewID() ID { return ID(uuid.NewString()) }

func (id ID) String() string { return string(id) }

// IsZero reports whether the identity is empty.
func (id ID) IsZero() bool { return id == "" }
