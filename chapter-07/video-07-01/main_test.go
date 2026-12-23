package main

import "testing"

func TestAnnounce(t *testing.T) {
	if got := announce(SMS{}, "Welcome"); got != "SMS: Welcome" {
		t.Fatal(got)
	}
}
