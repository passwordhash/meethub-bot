package usecase

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/passwordhash/cascade-hub-bot/internal/channel/models"
	pubmodels "github.com/passwordhash/cascade-hub-bot/internal/publication/models"
	"go.uber.org/mock/gomock"
)

const testChannelID = int64(-1001234567890)

func TestStartListsChannels(t *testing.T) {
	f := newMenuFixture(t)
	f.repository.EXPECT().GetSchedules(gomock.Any(), models.GetSchedulesFilters{}).Return([]models.Schedule{{ChannelID: testChannelID}, {ChannelID: -5}}, nil)
	f.send("/start")
	if got := f.lastKeyboard(); len(got) != 2 || got[0][0].Text != "Команда" || got[1][0].Text != "-5" || got[0][0].CallbackData != "ui:ch:-1001234567890" || got[1][0].CallbackData != "ui:ch:-5" {
		t.Fatalf("channel list = %+v", got)
	}
}

func TestChannelTitleRefresh(t *testing.T) {
	f := newMenuFixture(t)
	id := int64(-100456)
	for _, title := range []string{"Команда A", "Команда B"} {
		f.repository.EXPECT().GetSchedules(gomock.Any(), models.GetSchedulesFilters{}).Return([]models.Schedule{{ChannelID: id}}, nil)
		f.telegram.EXPECT().ChatTitle(gomock.Any(), id).Return(title, nil)
		f.send("/start")
		button := f.lastKeyboard()[0][0]
		f.expectSchedule(models.Schedule{ChannelID: id})
		f.callback(button.CallbackData)
		if button.Text != title || !strings.Contains(f.lastText, title) || len(f.lastKeyboard()) != 2 {
			t.Fatalf("channel title = %q, screen = %q", button.Text, f.lastText)
		}
	}
}

func TestStartWithoutChannels(t *testing.T) {
	f := newMenuFixture(t)
	f.repository.EXPECT().GetSchedules(gomock.Any(), models.GetSchedulesFilters{}).Return(nil, nil)
	f.telegram.EXPECT().Send(gomock.Any(), int64(1), "Сначала подключите канал командой /connect <ID канала>.").Return(nil)
	f.send("/start")
}

func TestDailyScreen(t *testing.T) {
	tests := []struct {
		name     string
		schedule models.Schedule
		want     []string
	}{
		{
			name: "grid offset and lead on",
			schedule: models.Schedule{ChannelID: testChannelID, PostOffsetMinutes: 60, LeadEnabled: true, DailyTimes: map[time.Weekday]time.Duration{
				time.Monday: 10 * time.Hour, time.Wednesday: 12*time.Hour + 30*time.Minute, time.Friday: 10 * time.Hour,
			}},
			want: []string{"Пн 10:00 / Вт — / Ср 12:30", "Чт — / Пт 10:00", "Сб — / Вс —", "Пост за 60 мин до дейлика", "Ведущий / Игнор-лист", "← Настройки канала"},
		},
		{
			name:     "empty grid lead off",
			schedule: models.Schedule{ChannelID: testChannelID, PostOffsetMinutes: 0},
			want:     []string{"Пн — / Вт — / Ср —", "Чт — / Пт —", "Сб — / Вс —", "Пост в начале дейлика", "Ведущий / Игнор-лист", "← Настройки канала"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newMenuFixture(t)
			f.expectSchedule(tt.schedule)
			f.callback("ui:daily:-1001234567890")
			if f.lastText != "📅 Дейлики (UTC+3)\nКоманда\n\nВыберите день, чтобы изменить время." {
				t.Fatalf("text = %q", f.lastText)
			}
			var got []string
			for _, row := range f.lastKeyboard() {
				var labels []string
				for _, button := range row {
					labels = append(labels, button.Text)
					if len(button.CallbackData) > 64 {
						t.Errorf("callback data %q exceeds Telegram limit", button.CallbackData)
					}
				}
				got = append(got, strings.Join(labels, " / "))
			}
			if strings.Join(got, "|") != strings.Join(tt.want, "|") {
				t.Fatalf("buttons = %v; want %v", got, tt.want)
			}
		})
	}
}

func TestSetDailyTimeFromButtonAndMessage(t *testing.T) {
	tests := []struct {
		name       string
		now        time.Time
		claimed    bool
		wantNotice string
	}{
		{name: "saved without notice", now: time.Date(2026, 10, 12, 9, 10, 0, 0, models.Moscow)},
		{name: "post already out for nearest date", now: time.Date(2026, 10, 12, 9, 10, 0, 0, models.Moscow), claimed: true, wantNotice: "Пост на пн, 12.10.2026 уже вышел: правка подействует со следующей недели."},
		{name: "nearest date is next week", now: time.Date(2026, 10, 13, 9, 10, 0, 0, models.Moscow), claimed: true, wantNotice: "Пост на пн, 19.10.2026 уже вышел: правка подействует со следующей недели."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newMenuFixture(t)
			f.uc.now = func() time.Time { return tt.now }
			f.expectSchedule(models.Schedule{ChannelID: testChannelID, PostOffsetMinutes: 60})
			f.callback("ui:day:-1001234567890:1")
			if got := f.lastKeyboard(); len(got) != 1 || len(got[0]) != 1 || got[0][0].Text != "Отмена" {
				t.Fatalf("prompt keyboard = %+v", got)
			}
			f.repository.EXPECT().SetDailyTime(gomock.Any(), testChannelID, time.Monday, 11*time.Hour+7*time.Minute).Return(nil)
			date, _ := models.MoscowDay(models.NextDateOf(tt.now, time.Monday))
			slots := []pubmodels.Slot(nil)
			if tt.claimed {
				slots = []pubmodels.Slot{{ChannelID: testChannelID, ScheduledAt: date.Add(10 * time.Hour), State: pubmodels.StatePublished}}
			}
			dayEnd := date.AddDate(0, 0, 1)
			f.slots.EXPECT().GetSlots(gomock.Any(), pubmodels.GetSlotsFilters{ChannelID: ptr(testChannelID), State: pubmodels.ClaimedStates, ScheduledFrom: &date, ScheduledTo: &dayEnd}).Return(slots, nil)
			f.expectSchedule(models.Schedule{ChannelID: testChannelID, PostOffsetMinutes: 60, DailyTimes: map[time.Weekday]time.Duration{time.Monday: 11*time.Hour + 7*time.Minute}})
			f.send("11:07")
			wantText := "📅 Дейлики (UTC+3)\nКоманда\n\nВыберите день, чтобы изменить время."
			if tt.wantNotice != "" {
				wantText = tt.wantNotice + "\n\n" + wantText
			}
			if f.lastText != wantText {
				t.Fatalf("text = %q; want %q", f.lastText, wantText)
			}
			if f.lastKeyboard()[0][0].Text != "Пн 11:07" {
				t.Fatalf("screen was not refreshed: %+v", f.lastKeyboard())
			}
			if _, waiting := f.uc.pending[1]; waiting {
				t.Fatal("pending input was not cleared after saving")
			}
		})
	}
}

func TestInvalidInputKeepsWaiting(t *testing.T) {
	tests := []struct {
		name     string
		callback string
		invalid  []string
		valid    string
		expect   func(*menuFixture)
	}{
		{
			name:     "daily time",
			callback: "ui:day:-1001234567890:3",
			invalid:  []string{"9:30", "24:00", "10:60", "утро", "10.30"},
			valid:    "23:59",
			expect: func(f *menuFixture) {
				f.repository.EXPECT().SetDailyTime(gomock.Any(), testChannelID, time.Wednesday, 23*time.Hour+59*time.Minute).Return(nil)
				f.slots.EXPECT().GetSlots(gomock.Any(), gomock.Any()).Return(nil, nil)
			},
		},
		{
			name:     "ignored user",
			callback: "ui:igna:-1001234567890",
			invalid:  []string{"0", "-5", "abc", "1.5", "@user"},
			valid:    "777",
			expect: func(f *menuFixture) {
				f.repository.EXPECT().AddIgnoredUser(gomock.Any(), testChannelID, int64(777)).Return(nil)
				f.repository.EXPECT().GetIgnoredUsers(gomock.Any(), gomock.Any()).Return(nil, nil)
			},
		},
		{
			name:     "custom offset",
			callback: "ui:offc:-1001234567890",
			invalid:  []string{"-1", "1440", "1.5", "час", ""},
			valid:    "1439",
			expect: func(f *menuFixture) {
				f.repository.EXPECT().SetPostOffset(gomock.Any(), testChannelID, 1439).Return(nil)
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newMenuFixture(t)
			f.expectSchedule(models.Schedule{ChannelID: testChannelID}).AnyTimes()
			f.callback(tt.callback)
			for _, text := range tt.invalid {
				f.telegram.EXPECT().Send(gomock.Any(), int64(1), gomock.Any()).Return(nil)
				f.send(text)
				if _, waiting := f.uc.pending[1]; !waiting {
					t.Fatalf("%q dropped the pending input", text)
				}
			}
			tt.expect(f)
			f.send(tt.valid)
			if _, waiting := f.uc.pending[1]; waiting {
				t.Fatal("pending input survived a valid value")
			}
		})
	}
}

func TestRemoveDay(t *testing.T) {
	f := newMenuFixture(t)
	withDay := models.Schedule{ChannelID: testChannelID, DailyTimes: map[time.Weekday]time.Duration{time.Tuesday: time.Hour}}
	f.expectSchedule(withDay)
	f.callback("ui:day:-1001234567890:2")
	row := f.lastKeyboard()[0]
	if len(row) != 2 || row[0].Text != "Убрать день" || row[0].CallbackData != "ui:del:-1001234567890:2" || row[1].Text != "Отмена" {
		t.Fatalf("prompt row = %+v", row)
	}
	f.repository.EXPECT().DeleteDailyTime(gomock.Any(), testChannelID, time.Tuesday).Return(nil)
	f.expectSchedule(models.Schedule{ChannelID: testChannelID})
	f.callback(row[0].CallbackData)
	if f.lastKeyboard()[0][1].Text != "Вт —" {
		t.Fatalf("screen = %+v", f.lastKeyboard())
	}
	if _, waiting := f.uc.pending[1]; waiting {
		t.Fatal("pending input survived day removal")
	}
}

func TestOffsetMenu(t *testing.T) {
	f := newMenuFixture(t)
	f.callback("ui:off:-1001234567890")
	var presets []string
	for _, button := range f.lastKeyboard()[0] {
		presets = append(presets, button.CallbackData)
	}
	if strings.Join(presets, " ") != "ui:offp:-1001234567890:15 ui:offp:-1001234567890:30 ui:offp:-1001234567890:60 ui:offp:-1001234567890:120" {
		t.Fatalf("presets = %v", presets)
	}
	if f.lastKeyboard()[1][0].Text != "Своё значение" {
		t.Fatalf("keyboard = %+v", f.lastKeyboard())
	}
	f.repository.EXPECT().SetPostOffset(gomock.Any(), testChannelID, 120).Return(nil)
	f.expectSchedule(models.Schedule{ChannelID: testChannelID, PostOffsetMinutes: 120})
	f.callback("ui:offp:-1001234567890:120")
	if f.lastKeyboard()[3][0].Text != "Пост за 120 мин до дейлика" {
		t.Fatalf("screen = %+v", f.lastKeyboard())
	}
}

func TestLeadMenu(t *testing.T) {
	f := newMenuFixture(t)
	f.expectSchedule(models.Schedule{ChannelID: testChannelID, LeadEnabled: true})
	f.callback("ui:host:-1001234567890")
	f.callback(f.lastKeyboard()[0][0].CallbackData)

	f.telegram.EXPECT().Send(gomock.Any(), int64(1), gomock.Any()).Return(nil)
	f.send("0")

	f.repository.EXPECT().SetLeadSettings(gomock.Any(), testChannelID, true, "team_lead").Return(nil)
	f.expectSchedule(models.Schedule{ChannelID: testChannelID, LeadEnabled: true, FixedLeadUsername: "team_lead"})
	f.send("@team_lead")
	if !strings.Contains(f.lastText, "@team_lead") {
		t.Fatalf("fixed lead status = %q", f.lastText)
	}

	f.repository.EXPECT().SetLeadSettings(gomock.Any(), testChannelID, true, "").Return(nil)
	f.expectSchedule(models.Schedule{ChannelID: testChannelID, LeadEnabled: true})
	f.callback(f.lastKeyboard()[1][0].CallbackData)
	if !strings.Contains(f.lastText, "Случайный из авторов отчётов") {
		t.Fatalf("random lead status = %q", f.lastText)
	}

	f.repository.EXPECT().SetLeadSettings(gomock.Any(), testChannelID, false, "").Return(nil)
	f.expectSchedule(models.Schedule{ChannelID: testChannelID})
	f.callback(f.lastKeyboard()[2][0].CallbackData)
	if !strings.Contains(f.lastText, "Выключен") {
		t.Fatalf("disabled lead status = %q", f.lastText)
	}
}

func TestIgnoredUsersMenu(t *testing.T) {
	f := newMenuFixture(t)
	filters := models.GetIgnoredUsersFilters{ChannelID: ptr(testChannelID)}
	f.repository.EXPECT().GetIgnoredUsers(gomock.Any(), filters).Return(nil, nil)
	f.callback("ui:ign:-1001234567890")
	if f.lastText != "Игнор-лист канала Команда пуст." {
		t.Fatalf("text = %q", f.lastText)
	}
	if got := f.lastKeyboard(); len(got) != 2 || got[0][0].CallbackData != "ui:igna:-1001234567890" || got[1][0].CallbackData != "ui:daily:-1001234567890" {
		t.Fatalf("empty list keyboard = %+v", got)
	}

	f.callback("ui:igna:-1001234567890")
	if got := f.lastKeyboard(); len(got) != 1 || got[0][0].Text != "Отмена" || got[0][0].CallbackData != "ui:ign:-1001234567890" {
		t.Fatalf("prompt keyboard = %+v", got)
	}
	f.repository.EXPECT().AddIgnoredUser(gomock.Any(), testChannelID, int64(9876543210)).Return(nil)
	f.repository.EXPECT().GetIgnoredUsers(gomock.Any(), filters).Return([]models.IgnoredUser{{ChannelID: testChannelID, UserID: 42}, {ChannelID: testChannelID, UserID: 9876543210}}, nil)
	f.send(" 9876543210 ")
	if _, waiting := f.uc.pending[1]; waiting {
		t.Fatal("pending input survived a valid user id")
	}
	got := f.lastKeyboard()
	if len(got) != 4 || got[0][0].Text != "❌ 42" || got[0][0].CallbackData != "ui:ignd:-1001234567890:42" || got[1][0].CallbackData != "ui:ignd:-1001234567890:9876543210" {
		t.Fatalf("list keyboard = %+v", got)
	}
	for _, row := range got {
		if len(row[0].CallbackData) > 64 {
			t.Errorf("callback data %q exceeds Telegram limit", row[0].CallbackData)
		}
	}

	f.repository.EXPECT().DeleteIgnoredUser(gomock.Any(), testChannelID, int64(42)).Return(nil)
	f.repository.EXPECT().GetIgnoredUsers(gomock.Any(), filters).Return([]models.IgnoredUser{{ChannelID: testChannelID, UserID: 9876543210}}, nil)
	f.callback(got[0][0].CallbackData)
	if got := f.lastKeyboard(); len(got) != 3 || got[0][0].Text != "❌ 9876543210" {
		t.Fatalf("list after removal = %+v", got)
	}

	f.repository.EXPECT().AddIgnoredUser(gomock.Any(), testChannelID, int64(5)).Return(models.ErrInvalidChannelID)
	f.telegram.EXPECT().Send(gomock.Any(), int64(1), "Канал больше не подключён.").Return(nil)
	f.callback("ui:igna:-1001234567890")
	f.send("5")
}

func TestPendingInputResets(t *testing.T) {
	tests := []struct {
		name  string
		reset func(*menuFixture)
	}{
		{name: "command", reset: func(f *menuFixture) {
			f.repository.EXPECT().GetSchedules(gomock.Any(), models.GetSchedulesFilters{}).Return(nil, nil)
			f.telegram.EXPECT().Send(gomock.Any(), int64(1), gomock.Any()).Return(nil)
			f.send("/start")
		}},
		{name: "unknown command", reset: func(f *menuFixture) { f.send("/unknown") }},
		{name: "cancel button", reset: func(f *menuFixture) {
			f.expectSchedule(models.Schedule{ChannelID: testChannelID})
			f.callback("ui:ch:-1001234567890")
		}},
		{name: "back to channels", reset: func(f *menuFixture) {
			f.repository.EXPECT().GetSchedules(gomock.Any(), models.GetSchedulesFilters{}).Return([]models.Schedule{{ChannelID: testChannelID}}, nil)
			f.callback("ui:list")
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newMenuFixture(t)
			f.expectSchedule(models.Schedule{ChannelID: testChannelID})
			f.callback("ui:day:-1001234567890:1")
			tt.reset(f)
			if _, waiting := f.uc.pending[1]; waiting {
				t.Fatal("pending input was not reset")
			}
			f.send("10:00")
		})
	}
}

func TestStaleAndMalformedButtons(t *testing.T) {
	tests := []string{"ui:menu", "ui:schedule", "ui:schedule:-1001234567890", "ui:lead", "ui:lead:-1001234567890:on", "ui:cancel", "ui:day:-1001234567890", "ui:day:1:2", "ui:ch:abc", "ui:host:-1001234567890:maybe", "ui:day:-1001234567890:9", "ui:offp:-1001234567890:1440", "ui:ign:-1001234567890:1", "ui:ignd:-1001234567890", "ui:ignd:-1001234567890:0", "ui:ignd:-1001234567890:abc", "other", ""}
	for _, data := range tests {
		t.Run(data, func(t *testing.T) {
			f := newMenuFixture(t)
			f.telegram.EXPECT().Send(gomock.Any(), int64(1), "Эта кнопка устарела. Откройте /start.").Return(nil)
			f.expectSchedule(models.Schedule{ChannelID: testChannelID}).AnyTimes()
			f.callback(data)
		})
	}
}

func TestDisconnectedChannelButtons(t *testing.T) {
	f := newMenuFixture(t)
	f.repository.EXPECT().GetSchedules(gomock.Any(), models.GetSchedulesFilters{ChannelID: ptr(testChannelID)}).Return(nil, nil)
	f.telegram.EXPECT().Send(gomock.Any(), int64(1), "Канал больше не подключён.").Return(nil)
	f.callback("ui:ch:-1001234567890")

	f.repository.EXPECT().SetLeadSettings(gomock.Any(), testChannelID, true, "").Return(models.ErrInvalidChannelID)
	f.telegram.EXPECT().Send(gomock.Any(), int64(1), "Канал больше не подключён.").Return(nil)
	f.callback("ui:hostmode:-1001234567890:random")

	f.repository.EXPECT().SetPostOffset(gomock.Any(), testChannelID, 15).Return(errors.New("database is down"))
	f.telegram.EXPECT().Send(gomock.Any(), int64(1), "Не удалось сохранить упреждение.").Return(nil)
	f.callback("ui:offp:-1001234567890:15")
}

func TestNotifyScheduleResets(t *testing.T) {
	f := newMenuFixture(t)
	f.repository.EXPECT().GetSchedules(gomock.Any(), models.GetSchedulesFilters{}).Return([]models.Schedule{
		{ChannelID: -1, ResetPending: true},
		{ChannelID: -2},
		{ChannelID: -3, ResetPending: true},
	}, nil)
	f.telegram.EXPECT().Send(gomock.Any(), int64(1), gomock.Cond(func(text string) bool { return strings.Contains(text, "-1 сброшено") })).Return(nil)
	f.repository.EXPECT().ClearScheduleReset(gomock.Any(), int64(-1)).Return(nil)
	f.telegram.EXPECT().Send(gomock.Any(), int64(1), gomock.Cond(func(text string) bool { return strings.Contains(text, "-3 сброшено") })).Return(errors.New("telegram is down"))
	if err := f.uc.notifyScheduleResets(context.Background()); err != nil {
		t.Fatal(err)
	}
}

type menuFixture struct {
	t          *testing.T
	uc         *ChannelUseCase
	repository *MockChannelRepository
	slots      *MockslotRepository
	telegram   *MockTelegramClient
	lastText   string
	keyboards  [][][]models.InlineButton
}

func TestChannelScreenWithMRBoard(t *testing.T) {
	f := newMenuFixture(t)
	f.uc.EnableMRBoard()
	f.expectSchedule(models.Schedule{ChannelID: testChannelID})
	f.callback("ui:ch:-1001234567890")
	menu := f.lastKeyboard()
	if !strings.Contains(f.lastText, "Команда") || len(menu) != 3 || menu[0][0].CallbackData != "ui:daily:-1001234567890" || menu[1][0].CallbackData != "ui:board:-1001234567890" || menu[2][0].CallbackData != "ui:list" {
		t.Fatalf("channel menu = %q %+v", f.lastText, menu)
	}
	f.expectSchedule(models.Schedule{ChannelID: testChannelID})
	f.callback(menu[1][0].CallbackData)
	got := f.lastKeyboard()
	for _, row := range got {
		if strings.HasPrefix(row[0].CallbackData, "ui:prt") {
			t.Fatalf("manual participants button is enabled: %+v", row)
		}
	}
	if row := got[len(got)-2]; row[0].Text != "🎲 Доска: по мячам" || row[0].CallbackData != "ui:view:-1001234567890" {
		t.Fatalf("board view button = %+v", row)
	}
}

func TestBoardViewCycles(t *testing.T) {
	f := newMenuFixture(t)
	f.uc.EnableMRBoard()
	f.expectSchedule(models.Schedule{ChannelID: testChannelID, BoardView: models.BoardViewBalls})
	f.repository.EXPECT().SetBoardView(gomock.Any(), testChannelID, models.BoardViewReviewer).Return(nil)
	f.expectSchedule(models.Schedule{ChannelID: testChannelID, BoardView: models.BoardViewReviewer})
	f.callback("ui:view:-1001234567890")
	if got := f.lastKeyboard(); got[len(got)-2][0].Text != "🎲 Доска: по ревьюверу" {
		t.Fatalf("view button after cycle = %+v", got[len(got)-2])
	}

	f.expectSchedule(models.Schedule{ChannelID: testChannelID, BoardView: models.BoardViewReviewer})
	f.repository.EXPECT().SetBoardView(gomock.Any(), testChannelID, models.BoardViewProject).Return(nil)
	f.expectSchedule(models.Schedule{ChannelID: testChannelID, BoardView: models.BoardViewProject})
	f.callback("ui:view:-1001234567890")
	if got := f.lastKeyboard(); got[len(got)-2][0].Text != "🎲 Доска: по проекту" {
		t.Fatalf("view button after second cycle = %+v", got[len(got)-2])
	}

	f.expectSchedule(models.Schedule{ChannelID: testChannelID, BoardView: models.BoardViewProject})
	f.repository.EXPECT().SetBoardView(gomock.Any(), testChannelID, models.BoardViewBalls).Return(nil)
	f.expectSchedule(models.Schedule{ChannelID: testChannelID, BoardView: models.BoardViewBalls})
	f.callback("ui:view:-1001234567890")
	if got := f.lastKeyboard(); got[len(got)-2][0].Text != "🎲 Доска: по мячам" {
		t.Fatalf("view button after third cycle = %+v", got[len(got)-2])
	}
}

func TestBoardPinLastToggle(t *testing.T) {
	f := newMenuFixture(t)
	f.uc.EnableMRBoard()
	for _, tc := range []struct {
		target  string
		enabled bool
		label   string
	}{
		{"on", true, "Доска MR — последний закреп: вкл."},
		{"off", false, "Доска MR — последний закреп: выкл."},
	} {
		f.repository.EXPECT().SetBoardPinLast(gomock.Any(), testChannelID, tc.enabled).Return(nil)
		f.expectSchedule(models.Schedule{ChannelID: testChannelID, BoardPinLast: tc.enabled})
		f.callback("ui:pinlast:-1001234567890:" + tc.target)
		if got := f.lastKeyboard(); got[len(got)-3][0].Text != tc.label {
			t.Fatalf("pin button = %+v", got[len(got)-3])
		}
	}
}

func TestBoardViewDisabledWithoutGitLab(t *testing.T) {
	f := newMenuFixture(t)
	f.telegram.EXPECT().Send(gomock.Any(), int64(1), staleButtonResponse).Return(nil)
	f.callback("ui:view:-1001234567890")
}

func TestParticipantsMenuDisabledWithoutGitLab(t *testing.T) {
	f := newMenuFixture(t)
	f.telegram.EXPECT().Send(gomock.Any(), int64(1), staleButtonResponse).Return(nil)
	f.callback("ui:prt:-1001234567890")
}

func TestManualParticipantsDisabledWithGitLab(t *testing.T) {
	for _, callback := range []string{"ui:prt:-1001234567890", "ui:prta:-1001234567890", "ui:prtd:-1001234567890:yarik"} {
		t.Run(callback, func(t *testing.T) {
			f := newMenuFixture(t)
			f.uc.EnableMRBoard()
			f.telegram.EXPECT().Send(gomock.Any(), int64(1), staleButtonResponse).Return(nil)
			f.callback(callback)
			if len(f.uc.pending) != 0 {
				t.Fatal("manual input enabled")
			}
		})
	}
}

func TestParticipantsMenu(t *testing.T) {
	f := newMenuFixture(t)
	f.uc.EnableMRBoard()
	f.uc.manualParticipants = true
	filters := models.GetParticipantsFilters{ChannelID: ptr(testChannelID)}
	f.repository.EXPECT().GetParticipants(gomock.Any(), filters).Return(nil, nil)
	f.callback("ui:prt:-1001234567890")
	if f.lastText != "Участников канала Команда нет: доска MR для него не ведётся." {
		t.Fatalf("text = %q", f.lastText)
	}
	if got := f.lastKeyboard(); len(got) != 2 || got[0][0].CallbackData != "ui:prta:-1001234567890" || got[1][0].CallbackData != "ui:board:-1001234567890" {
		t.Fatalf("empty list keyboard = %+v", got)
	}

	f.callback("ui:prta:-1001234567890")
	if got := f.lastKeyboard(); len(got) != 1 || got[0][0].Text != "Отмена" || got[0][0].CallbackData != "ui:prt:-1001234567890" {
		t.Fatalf("prompt keyboard = %+v", got)
	}
	for _, invalid := range []string{"yarik", "Яр @yarik", "a/b @yarik", strings.Repeat("a", 40) + " x", "yarik " + strings.Repeat("я", 65)} {
		f.telegram.EXPECT().Send(gomock.Any(), int64(1), gomock.Any()).Return(nil)
		f.send(invalid)
		if _, waiting := f.uc.pending[1]; !waiting {
			t.Fatalf("input %q dropped the pending participant", invalid)
		}
	}
	username := strings.Repeat("z", models.MaxGitLabUsernameLength)
	f.repository.EXPECT().SetParticipant(gomock.Any(), models.Participant{ChannelID: testChannelID, GitLabUsername: "yarik", TelegramLabel: "@yarik Ярослав"}).Return(nil)
	f.repository.EXPECT().GetParticipants(gomock.Any(), filters).Return([]models.Participant{{ChannelID: testChannelID, GitLabUsername: "yarik", TelegramLabel: "@yarik Ярослав"}, {ChannelID: testChannelID, GitLabUsername: username, TelegramLabel: "Z"}}, nil)
	f.send(" @Yarik  @yarik Ярослав ")
	if _, waiting := f.uc.pending[1]; waiting {
		t.Fatal("pending input survived a valid participant")
	}
	got := f.lastKeyboard()
	if len(got) != 4 || got[0][0].Text != "❌ yarik → @yarik Ярослав" || got[0][0].CallbackData != "ui:prtd:-1001234567890:yarik" {
		t.Fatalf("list keyboard = %+v", got)
	}
	for _, row := range got {
		if len(row[0].CallbackData) > 64 {
			t.Errorf("callback data %q exceeds Telegram limit", row[0].CallbackData)
		}
	}

	f.repository.EXPECT().DeleteParticipant(gomock.Any(), testChannelID, "yarik").Return(nil)
	f.repository.EXPECT().GetParticipants(gomock.Any(), filters).Return(nil, nil)
	f.callback(got[0][0].CallbackData)

	f.telegram.EXPECT().Send(gomock.Any(), int64(1), staleButtonResponse).Return(nil)
	f.callback("ui:prtd:-1001234567890:BAD!")
}

func newMenuFixture(t *testing.T) *menuFixture {
	ctrl := gomock.NewController(t)
	f := &menuFixture{t: t, repository: NewMockChannelRepository(ctrl), slots: NewMockslotRepository(ctrl), telegram: NewMockTelegramClient(ctrl)}
	f.uc = NewChannelUseCase(1, f.repository, f.slots, f.telegram, nil)
	f.telegram.EXPECT().ChatTitle(gomock.Any(), testChannelID).Return("Команда", nil).AnyTimes()
	f.telegram.EXPECT().ChatTitle(gomock.Any(), int64(-5)).Return("", errors.New("unavailable")).AnyTimes()
	f.telegram.EXPECT().AnswerCallback(gomock.Any(), gomock.Any(), "").Return(nil).AnyTimes()
	f.telegram.EXPECT().SendKeyboard(gomock.Any(), int64(1), gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, _ int64, text string, keyboard [][]models.InlineButton) error {
		f.lastText = text
		f.keyboards = append(f.keyboards, keyboard)
		return nil
	}).AnyTimes()
	return f
}

func (f *menuFixture) expectSchedule(schedule models.Schedule) *gomock.Call {
	return f.repository.EXPECT().GetSchedules(gomock.Any(), models.GetSchedulesFilters{ChannelID: &schedule.ChannelID}).Return([]models.Schedule{schedule}, nil)
}

func (f *menuFixture) callback(data string) {
	f.t.Helper()
	update := models.Update{Kind: "callback_query", CallbackQueryID: "query", CallbackData: data, ChatID: 1}
	if err := f.uc.handle(context.Background(), update); err != nil {
		f.t.Fatal(err)
	}
}

func (f *menuFixture) send(text string) {
	f.t.Helper()
	if err := f.uc.handle(context.Background(), models.Update{Kind: "message", ChatID: 1, Text: text}); err != nil {
		f.t.Fatal(err)
	}
}

func (f *menuFixture) lastKeyboard() [][]models.InlineButton {
	f.t.Helper()
	if len(f.keyboards) == 0 {
		f.t.Fatal("no keyboard was sent")
	}
	return f.keyboards[len(f.keyboards)-1]
}

func ptr[T any](value T) *T { return &value }
