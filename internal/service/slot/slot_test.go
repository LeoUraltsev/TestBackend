package slot

import (
	"context"
	"reflect"
	"testing"
	"time"
)

func TestServiceSlot_AvailableSlots(t *testing.T) {
	type fields struct {
		repoSlot RepositorySlot
		log      *slog.Logger
	}
	type args struct {
		ctx    context.Context
		roomID string
		date   time.Time
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    []*room.Slot
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &ServiceSlot{
				repoSlot: tt.fields.repoSlot,
				log:      tt.fields.log,
			}
			got, err := s.AvailableSlots(tt.args.ctx, tt.args.roomID, tt.args.date)
			if (err != nil) != tt.wantErr {
				t.Errorf("AvailableSlots() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("AvailableSlots() got = %v, want %v", got, tt.want)
			}
		})
	}
}
