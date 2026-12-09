package models

import "regexp"

var leadUsernamePattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{0,31}$`)

func ValidLeadUsername(username string) bool {
	return leadUsernamePattern.MatchString(username)
}
