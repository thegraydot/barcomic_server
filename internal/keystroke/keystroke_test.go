package keystroke

import (
	"errors"
	"strings"
	"testing"
)

func TestValidateInput(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		input   string
		wantErr error
	}{
		{name: "one digit", input: "0"},
		{name: "two digits", input: "12"},
		{name: "upc", input: "759606096015"},
		{name: "upc with ean5", input: "12345678901234567"},
		{name: "twenty digits", input: "01234567890123456789"},
		{name: "empty", input: "", wantErr: ErrInvalidInput},
		{name: "letters", input: "abc", wantErr: ErrInvalidInput},
		{name: "letters after digits", input: "123abc", wantErr: ErrInvalidInput},
		{name: "letters before digits", input: "abc123", wantErr: ErrInvalidInput},
		{name: "letter between digits", input: "1a2", wantErr: ErrInvalidInput},
		{name: "symbols", input: "+^%~()", wantErr: ErrInvalidInput},
		{name: "plus between digits", input: "123+456", wantErr: ErrInvalidInput},
		{name: "caret before digits", input: "^789", wantErr: ErrInvalidInput},
		// Arabic-Indic digits U+0660..U+0669 look like digits but are not ASCII
		{name: "arabic-indic digits", input: "٠١٢٣", wantErr: ErrInvalidInput},
		{name: "ten arabic-indic digits", input: "١٢٣٤٥٦٧٨٩٠", wantErr: ErrInvalidInput},
		{name: "space", input: " ", wantErr: ErrInvalidInput},
		{name: "space between digits", input: "123 456", wantErr: ErrInvalidInput},
		{name: "trailing newline", input: "789\n", wantErr: ErrInvalidInput},
		{name: "leading tab", input: "\t123", wantErr: ErrInvalidInput},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if err := validateInput(tc.input); !errors.Is(err, tc.wantErr) {
				t.Errorf("validateInput(%q) = %v, want %v", tc.input, err, tc.wantErr)
			}
		})
	}
}

func TestBuildArgs(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		args        []string
		wantCommand string
		want        []string
	}{
		{
			name:        "windows types the barcode and enter",
			args:        buildWindowsArgs("759606096015"),
			wantCommand: "powershell.exe",
			want:        []string{"-NoProfile", "-NonInteractive", "759606096015", "{ENTER}"},
		},
		{
			name:        "darwin types the barcode and return",
			args:        buildDarwinArgs("759606096015"),
			wantCommand: "osascript",
			want:        []string{"759606096015", "key code 36"},
		},
		{
			name:        "x11 clears modifiers and ends the options before the barcode",
			args:        buildLinuxX11TypeArgs("759606096015"),
			wantCommand: "xdotool",
			want:        []string{"--clearmodifiers", "-- 759606096015"},
		},
		{
			name:        "x11 presses return",
			args:        buildLinuxX11ReturnArgs(),
			wantCommand: "xdotool",
			want:        []string{"Return"},
		},
		{
			name:        "wayland ends the options before the barcode",
			args:        buildLinuxWaylandTypeArgs("759606096015"),
			wantCommand: "ydotool",
			want:        []string{"-- 759606096015"},
		},
		{
			name:        "wayland presses and releases enter",
			args:        buildLinuxWaylandReturnArgs(),
			wantCommand: "ydotool",
			want:        []string{"28:1 28:0"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if tc.args[0] != tc.wantCommand {
				t.Errorf("command = %q, want %q", tc.args[0], tc.wantCommand)
			}
			joined := strings.Join(tc.args, " ")
			for _, w := range tc.want {
				if !strings.Contains(joined, w) {
					t.Errorf("args %q do not contain %q", joined, w)
				}
			}
		})
	}
}
