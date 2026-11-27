package authsvc

import "testing"

func TestSecureEqual(t *testing.T) {
	cases := []struct {
		name  string
		left  string
		right string
		want  bool
	}{
		{name: "same", left: "redakcja-2024", right: "redakcja-2024", want: true},
		{name: "different", left: "redakcja-2024", right: "redakcja-2025", want: false},
		{name: "shorter", left: "redakcja", right: "redakcja-2024", want: false},
		{name: "empty", left: "", right: "", want: true},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if got := secureEqual(test.left, test.right); got != test.want {
				t.Fatalf("secureEqual(%q, %q) = %v, want %v", test.left, test.right, got, test.want)
			}
		})
	}
}

func TestRegisterEditorWithoutConfiguredKey(t *testing.T) {
	service := NewService(nil, nil, 0)

	_, _, err := service.RegisterEditor(nil, "Jan", "jan@example.com", "haslo", "cokolwiek", "")
	if err != ErrEditorKeyRequired {
		t.Fatalf("err = %v, want ErrEditorKeyRequired", err)
	}
	if !IsEditorKeyProblem(err) {
		t.Fatal("IsEditorKeyProblem should recognise a missing key")
	}
}

func TestRegisterEditorWithWrongKey(t *testing.T) {
	service := NewService(nil, nil, 0)

	_, _, err := service.RegisterEditor(nil, "Jan", "jan@example.com", "haslo", "zle", "dobre")
	if err != ErrEditorKeyInvalid {
		t.Fatalf("err = %v, want ErrEditorKeyInvalid", err)
	}
	if !IsEditorKeyProblem(err) {
		t.Fatal("IsEditorKeyProblem should recognise a wrong key")
	}
}
