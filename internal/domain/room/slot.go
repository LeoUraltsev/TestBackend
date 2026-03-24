package room

import (
	"time"

	"github.com/google/uuid"
)

type Slot struct {
	id     uuid.UUID
	roomId uuid.UUID
	start  time.Time
	end    time.Time
}

func (s *Slot) ID() uuid.UUID {
	return s.id
}

func (s *Slot) RoomId() uuid.UUID {
	return s.roomId
}

func (s *Slot) Start() time.Time {
	return s.start
}

func (s *Slot) End() time.Time {
	return s.end
}

func GenerateSlot(roomID uuid.UUID, schedule *Schedule, dateStart time.Time, days int, duration time.Duration) []*Slot {
	var slots []*Slot
	dateStart = dateStart.UTC()
	for i := range days {
		d := dateStart.AddDate(0, 0, i)

		if !checkDais(schedule.daysOfWeek, int(d.Weekday())) {
			continue
		}

		dayStart := time.Date(
			d.Year(),
			d.Month(),
			d.Day(),
			schedule.startTime.Hour(),
			schedule.startTime.Minute(),
			0, 0,
			time.UTC,
		)

		dayEnd := time.Date(
			d.Year(),
			d.Month(),
			d.Day(),
			schedule.endTime.Hour(),
			schedule.endTime.Minute(),
			0, 0,
			time.UTC,
		)

		current := dayStart

		for current.Add(duration).Before(dayEnd) || current.Add(duration).Equal(dayEnd) {
			slotEnd := current.Add(duration)

			slots = append(slots, &Slot{
				id:     uuid.New(),
				roomId: roomID,
				start:  current,
				end:    slotEnd,
			})

			current = slotEnd
		}

	}
	return slots

}

func checkDais(daysOfWeek []int, weekday int) bool {
	if weekday == 0 {
		weekday = 7
	}

	for _, d := range daysOfWeek {
		if d == weekday {
			return true
		}
	}
	return false
}
