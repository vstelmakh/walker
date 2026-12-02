package tilde

import "testing"

func TestAbbreviate(t *testing.T) {
	tests := []struct {
		path, home, want string
	}{
		{path: "/home/alice", home: "/home/alice", want: "~"},
		{path: "/home/alice/projects", home: "/home/alice", want: "~/projects"},
		{path: "/home/alicia", home: "/home/alice", want: "/home/alicia"},
		{path: "/tmp", home: "/home/alice", want: "/tmp"},
		{path: "/home/alice", home: "", want: "/home/alice"},
		{path: "/home/alice/projects", home: "/home/alice/", want: "~/projects"},
		{path: "/home/alice", home: "/home/alice/", want: "~"},
		{path: "/tmp", home: "/", want: "~/tmp"},
	}
	for _, test := range tests {
		if got := Abbreviate(test.path, test.home); got != test.want {
			t.Errorf("Abbreviate(%q, %q) = %q, want %q", test.path, test.home, got, test.want)
		}
	}
}

func TestExpand(t *testing.T) {
	tests := []struct {
		path, home, want string
	}{
		{path: "~", home: "/home/alice", want: "/home/alice"},
		{path: "~/projects/*", home: "/home/alice", want: "/home/alice/projects/*"},
		{path: "~bob/projects", home: "/home/alice", want: "~bob/projects"},
		{path: "/tmp/~", home: "/home/alice", want: "/tmp/~"},
		{path: "projects/*", home: "", want: "projects/*"},
	}
	for _, test := range tests {
		got, err := Expand(test.path, test.home)
		if err != nil {
			t.Fatalf("Expand(%q, %q) error: %v", test.path, test.home, err)
		}
		if got != test.want {
			t.Errorf("Expand(%q, %q) = %q, want %q", test.path, test.home, got, test.want)
		}
	}
}

func TestExpandWithoutHome(t *testing.T) {
	if _, err := Expand("~/projects", ""); err == nil {
		t.Fatal("Expand() error = nil, want error")
	}
}
