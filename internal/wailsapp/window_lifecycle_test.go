package wailsapp

import (
	"reflect"
	"testing"
)

func TestRevealWindowDoesNotRequireNativeHandle(t *testing.T) {
	var calls []string
	revealWindow(
		func() { calls = append(calls, "show") },
		func() { calls = append(calls, "focus") },
		func() uintptr {
			calls = append(calls, "native-handle")
			return 0
		},
		true,
	)

	want := []string{"show", "native-handle", "focus"}
	if !reflect.DeepEqual(calls, want) {
		t.Fatalf("revealWindow calls = %v, want %v", calls, want)
	}
}

func TestIsAutostartLaunchOnlyMatchesDedicatedArgument(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want bool
	}{
		{name: "normal", args: []string{"shirashi.exe"}, want: false},
		{name: "explicit", args: []string{"shirashi.exe", autostartArg}, want: true},
		{name: "later argument", args: []string{"shirashi.exe", "--debug", autostartArg}, want: true},
		{name: "similar text", args: []string{"shirashi.exe", autostartArg + "=1"}, want: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := isAutostartLaunch(tc.args); got != tc.want {
				t.Fatalf("isAutostartLaunch(%v) = %v, want %v", tc.args, got, tc.want)
			}
		})
	}
}
