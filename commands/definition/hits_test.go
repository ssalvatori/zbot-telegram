package command_definition

import (
	"testing"

	"github.com/ssalvatori/zbot-telegram/repository"
)

type hitTrackingRepository struct {
	*repository.ZbotDatabaseMock
	increaseHitsCalls int
}

func (r *hitTrackingRepository) IncreaseHits(_ uint) error {
	r.increaseHitsCalls++
	return nil
}

func TestDefinitionHitsIncreaseOnlyForQuestionMarkCommand(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		process   func(repository.DefinitionRepository, string) error
		wantCalls int
	}{
		{
			name:  "!who does not increase hits",
			input: "!who foo",
			process: func(db repository.DefinitionRepository, input string) error {
				handler := WhoCommand{Db: db}
				_, err := handler.ProcessText(input, userTest, 0, "testchat", false, false)
				return err
			},
			wantCalls: 0,
		},
		{
			name:  "? increases hits",
			input: "? foo",
			process: func(db repository.DefinitionRepository, input string) error {
				handler := GetCommand{Db: db}
				_, err := handler.ProcessText(input, userTest, 0, "testchat", false, false)
				return err
			},
			wantCalls: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := &hitTrackingRepository{
				ZbotDatabaseMock: &repository.ZbotDatabaseMock{
					Term:    "foo",
					Meaning: "bar",
					Author:  "ssalvatori",
				},
			}

			if err := tt.process(db, tt.input); err != nil {
				t.Fatalf("%s ProcessText(%q) error = %v, want nil", tt.name, tt.input, err)
			}
			if db.increaseHitsCalls != tt.wantCalls {
				t.Errorf("%s ProcessText(%q) IncreaseHits calls = %d, want %d", tt.name, tt.input, db.increaseHitsCalls, tt.wantCalls)
			}
		})
	}
}
