/*
Copyright © 2026 Julian Easterling

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package spinner

import (
	"strings"
	"testing"
	"time"

	"github.com/theckman/yacspin"
)

// firstWrite is a writer that passes on its first write and drops the rest.
type firstWrite chan string

func TestNew_ReturnsAStoppedSpinner(t *testing.T) {
	for _, message := range []string{"", "Working..."} {
		s, err := New(message)
		if err != nil {
			t.Fatalf("New(%q) error = %v, want nil", message, err)
		}

		if got := s.Status(); got != yacspin.SpinnerStopped {
			t.Errorf("New(%q) status = %v, want %v", message, got, yacspin.SpinnerStopped)
		}
	}
}

func TestConfig_ShowsTheMessageBesideTheSpinner(t *testing.T) {
	written := make(firstWrite, 1)

	cfg := config("Working...")
	cfg.Writer = written
	// Fixed, so the output is the same when the tests run in a terminal.
	cfg.TerminalMode = yacspin.ForceNoTTYMode | yacspin.ForceDumbTerminalMode

	s, err := yacspin.New(cfg)
	if err != nil {
		t.Fatalf("yacspin.New() error = %v, want nil", err)
	}

	if err := s.Start(); err != nil {
		t.Fatalf("Start() error = %v, want nil", err)
	}

	defer s.Stop() //nolint:errcheck

	// The spinner paints in the background, so stopping it right after Start
	// could end it before it has written anything.
	select {
	case out := <-written:
		if !strings.Contains(out, " Working...") {
			t.Errorf("wrote %q, want the message after a space", out)
		}
	case <-time.After(5 * time.Second):
		t.Error("the spinner wrote nothing within 5 seconds")
	}
}

func (w firstWrite) Write(p []byte) (int, error) {
	select {
	case w <- string(p):
	default:
	}

	return len(p), nil
}
