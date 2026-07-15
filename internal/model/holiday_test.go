package model

import (
	"reflect"
	"testing"
)

func TestHolidayReminderSettingAppliesToYear(t *testing.T) {
	tests := []struct {
		name    string
		setting HolidayReminderSetting
		year    int
		want    bool
	}{
		{"all", HolidayReminderSetting{YearMode: HolidayYearModeAll}, 2099, true},
		{"only matches", HolidayReminderSetting{YearMode: HolidayYearModeOnly, YearStart: 2028}, 2028, true},
		{"only misses", HolidayReminderSetting{YearMode: HolidayYearModeOnly, YearStart: 2028}, 2029, false},
		{"future includes end", HolidayReminderSetting{YearMode: HolidayYearModeFuture, YearStart: 2026, YearCount: 3}, 2028, true},
		{"future excludes next", HolidayReminderSetting{YearMode: HolidayYearModeFuture, YearStart: 2026, YearCount: 3}, 2029, false},
		{"selected", HolidayReminderSetting{YearMode: HolidayYearModeSelected, Years: []int{2026, 2030}}, 2030, true},
		{"selected misses", HolidayReminderSetting{YearMode: HolidayYearModeSelected, Years: []int{2026, 2030}}, 2028, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.setting.AppliesToYear(tt.year); got != tt.want {
				t.Fatalf("AppliesToYear(%d) = %v, want %v", tt.year, got, tt.want)
			}
		})
	}
}

func TestNormalizeHolidayYears(t *testing.T) {
	got := NormalizeHolidayYears([]int{2030, 2026, 2030, 1800, 2101})
	want := []int{2026, 2030}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("NormalizeHolidayYears() = %v, want %v", got, want)
	}
}
