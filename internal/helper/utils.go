// Package helper provides utility functions used across the application.
package helper

// Contains checks if string s contains substr using prefix, suffix, or infix matching
func Contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) &&
		(HasPrefix(s, substr) || HasSuffix(s, substr) || HasInfix(s, substr)))
}

// HasPrefix checks if string s starts with the given prefix
func HasPrefix(s, prefix string) bool {
	return len(s) >= len(prefix) && s[0:len(prefix)] == prefix
}

// HasSuffix checks if string s ends with the given suffix
func HasSuffix(s, suffix string) bool {
	return len(s) >= len(suffix) && s[len(s)-len(suffix):] == suffix
}

// HasInfix checks if string s contains infix anywhere in the middle
func HasInfix(s, infix string) bool {
	for i := 0; i <= len(s)-len(infix); i++ {
		if s[i:i+len(infix)] == infix {
			return true
		}
	}
	return false
}
