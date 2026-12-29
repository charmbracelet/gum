package confirm

import (
	"context"
	"errors"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/gum/v2/internal/exit"
)

func newTestModel(defaultConfirmation bool) model {
	return model{
		prompt:           "Are you sure?",
		affirmative:      "Yes",
		negative:         "No",
		confirmation:     defaultConfirmation,
		defaultSelection: defaultConfirmation,
		keys:             defaultKeymap("Yes", "No"),
	}
}

func TestConfirmResultExternalQuitReturnsExit1(t *testing.T) {
	// Bubble Tea translates SIGTERM into tea.QuitMsg, returning the model with
	// a nil error without the user submitting an answer. Even with default=true,
	// confirm must not exit 0 (affirmative).
	m := newTestModel(true)
	err := confirmResult(m, false, nil)
	var exitErr exit.ErrExit
	if !errors.As(err, &exitErr) || exitErr != exit.ErrExit(1) {
		t.Fatalf("expected exit 1 on unsubmitted quit, got %v", err)
	}
}

func TestConfirmResultTimeoutPreservesDefault(t *testing.T) {
	mTrue := newTestModel(true)
	if err := confirmResult(mTrue, false, context.DeadlineExceeded); err != nil {
		t.Fatalf("expected nil on timeout with default=true, got %v", err)
	}

	mFalse := newTestModel(false)
	err := confirmResult(mFalse, false, context.DeadlineExceeded)
	var exitErr exit.ErrExit
	if !errors.As(err, &exitErr) || exitErr != exit.ErrExit(1) {
		t.Fatalf("expected exit 1 on timeout with default=false, got %v", err)
	}
}

func TestConfirmKeyUpdatesSetSubmitted(t *testing.T) {
	tests := []struct {
		name         string
		defaultVal   bool
		msg          tea.KeyPressMsg
		wantSubmit   bool
		wantConfirm  bool
		wantExitZero bool
	}{
		{
			name:         "enter submits default true",
			defaultVal:   true,
			msg:          tea.KeyPressMsg{Code: tea.KeyEnter},
			wantSubmit:   true,
			wantConfirm:  true,
			wantExitZero: true,
		},
		{
			name:         "y confirms affirmatively",
			defaultVal:   false,
			msg:          tea.KeyPressMsg{Code: 'y', Text: "y"},
			wantSubmit:   true,
			wantConfirm:  true,
			wantExitZero: true,
		},
		{
			name:         "n confirms negatively",
			defaultVal:   true,
			msg:          tea.KeyPressMsg{Code: 'n', Text: "n"},
			wantSubmit:   true,
			wantConfirm:  false,
			wantExitZero: false,
		},
		{
			name:         "esc quits negatively",
			defaultVal:   true,
			msg:          tea.KeyPressMsg{Code: tea.KeyEscape},
			wantSubmit:   true,
			wantConfirm:  false,
			wantExitZero: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tm, _ := newTestModel(tc.defaultVal).Update(tc.msg)
			got := tm.(model)
			if got.submitted != tc.wantSubmit {
				t.Fatalf("submitted=%v want %v", got.submitted, tc.wantSubmit)
			}
			if got.confirmation != tc.wantConfirm {
				t.Fatalf("confirmation=%v want %v", got.confirmation, tc.wantConfirm)
			}
			err := confirmResult(got, false, nil)
			if tc.wantExitZero && err != nil {
				t.Fatalf("expected nil error, got %v", err)
			}
			if !tc.wantExitZero && err == nil {
				t.Fatalf("expected non-zero exit error, got nil")
			}
		})
	}
}
