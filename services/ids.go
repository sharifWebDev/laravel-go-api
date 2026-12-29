package services

import "uuid"

// newID returns a time-ordered (v7) UUID, matching the framework's own key generation.
func newID() uuid.UUID { return uuid.NewV7() }
