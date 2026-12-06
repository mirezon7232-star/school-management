package handlers

// স্কুলে Class 6 থেকে Class 10, প্রতিটায় Section A, B, C
// নতুন class বা section লাগলে শুধু এই দুইটা list বদলাও

import "strings"

var SchoolClasses = []string{"Class Six", "Class Seven", "Class Eight", "Class Nine", "Class Ten"}

var SchoolSections = []string{"A", "B", "C"}

// fixClassName - "Class 8", "class eight", "8" সব -> "Class Eight"
func fixClassName(name string) (string, bool) {
	numbers := []string{"6", "7", "8", "9", "10"}
	words := []string{"six", "seven", "eight", "nine", "ten"}

	n := strings.ToLower(strings.TrimSpace(name))
	n = strings.TrimSpace(strings.TrimPrefix(n, "class"))

	for i := range SchoolClasses {
		if n == numbers[i] || n == words[i] {
			return SchoolClasses[i], true
		}
	}
	return name, false
}

// fixSection - "a" -> "A", শুধু A, B, C চলবে
func fixSection(section string) (string, bool) {
	s := strings.ToUpper(strings.TrimSpace(section))
	for _, x := range SchoolSections {
		if s == x {
			return s, true
		}
	}
	return section, false
}
