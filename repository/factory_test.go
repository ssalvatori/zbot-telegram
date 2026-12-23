package repository

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name    string
		conf    Config
		wantErr bool
	}{
		{name: "no engine", conf: Config{}, wantErr: true},
		{name: "unsupported engine", conf: Config{Engine: "mysql"}, wantErr: true},
		{name: "sqlite", conf: Config{Engine: "sqlite", File: "zbot.db"}, wantErr: true}, // sqlite requires direct creation
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := New(tt.conf)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
				return
			}
			assert.NoError(t, err)
			assert.NotNil(t, got)
		})
	}
}
