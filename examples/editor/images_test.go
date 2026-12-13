// Copyright (c) 2026 Neomantra Corp.
// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"context"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"nimbleterminal.dev/ntnodegraph/editor"
)

// Run the demo through Bubble Tea's renderer without a physical terminal.
func TestVectorImageOutput(t *testing.T) {
	for _, tc := range []struct {
		protocol tea.ImageProtocol
		prefix   string
	}{
		{tea.ImageProtocolSixel, "\x1bP0;1q"},
		{tea.ImageProtocolITerm2, "\x1b]1337;File="},
	} {
		t.Run(tc.protocol.String(), func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			out := &imageOutput{prefix: []byte(tc.prefix), seen: make(chan struct{})}
			p := tea.NewProgram(newEditorDemo(editor.RenderVector), tea.WithContext(ctx),
				tea.WithInput(nil), tea.WithOutput(out), tea.WithoutSignalHandler(),
				tea.WithWindowSize(60, 16), tea.WithImageProtocol(tc.protocol))
			go func() {
				select {
				case <-out.seen:
					p.Send(tea.KeyPressMsg{Code: 'q', Text: "q"})
				case <-ctx.Done():
				}
			}()
			if _, err := p.Run(); err != nil {
				t.Fatal(err)
			}
			if !bytes.Contains(out.buf.Bytes(), out.prefix) {
				t.Fatal("no graphics output")
			}
		})
	}
}

type imageOutput struct {
	buf    bytes.Buffer
	prefix []byte
	seen   chan struct{}
}

func (o *imageOutput) Write(b []byte) (int, error) {
	n, err := o.buf.Write(b)
	select {
	case <-o.seen:
	default:
		if bytes.Contains(o.buf.Bytes(), o.prefix) {
			close(o.seen)
		}
	}
	return n, err
}
