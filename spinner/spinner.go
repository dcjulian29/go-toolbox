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

// Package spinner shows that a command-line program is busy while slow work
// runs.
package spinner

import (
	"time"

	"github.com/theckman/yacspin"
)

// New returns a stopped spinner in the standard style for command-line tools:
// 100 ms tick interval, yellow foreground, charset 69. message is shown
// beside the spinner; an empty message shows the spinner alone.
//
// Call Start before the work begins, and Stop when it ends and before
// printing anything else, since both write to stdout:
//
//	s, err := spinner.New("Checking which VMs are up...")
//	if err != nil {
//		return err
//	}
//
//	_ = s.Start()
//	out, err := slowWork()
//	_ = s.Stop()
//
// When stdout is not a terminal, the spinner is not animated.
func New(message string) (*yacspin.Spinner, error) {
	return yacspin.New(config(message))
}

// config is separate from New so that tests can send the output to a buffer.
func config(message string) yacspin.Config {
	cfg := yacspin.Config{
		Frequency: 100 * time.Millisecond,
		Colors:    []string{"fgYellow"},
		CharSet:   yacspin.CharSets[69],
		Message:   message,
	}

	// yacspin puts nothing between the spinner and the message by itself.
	if message != "" {
		cfg.Suffix = " "
	}

	return cfg
}
