package usecase

import (
	"strings"
	"testing"

	"github.com/passwordhash/cascade-hub-bot/internal/channel/models"
	"go.uber.org/mock/gomock"
)

func TestBoardChatMenu(t *testing.T) {
	f := newMenuFixture(t)
	ctrl := gomock.NewController(t)
	settings := NewMockboardSettings(ctrl)
	verifier := NewMockboardChatVerifier(ctrl)
	f.uc.EnableMRBoardV2(settings, verifier)
	schedule := models.Schedule{ChannelID: testChannelID}
	targetID := int64(-200)
	f.telegram.EXPECT().ChatTitle(gomock.Any(), targetID).Return("Ревью", nil)
	ctx := gomock.Any()

	f.expectSchedule(schedule)
	f.callback(callbackData(actionBoard, testChannelID))
	keyboard := f.lastKeyboard()
	button := keyboard[len(keyboard)-2][1]
	if button.CallbackData != callbackData(actionBoardChat, testChannelID) {
		t.Fatalf("board settings button = %+v", button)
	}
	f.expectSchedule(schedule)
	settings.EXPECT().BoardChat(ctx, testChannelID).Return(int64(0), nil)
	f.callback(button.CallbackData)

	verifier.EXPECT().CanUseBoardChat(ctx, targetID).Return(false, nil)
	f.telegram.EXPECT().Send(ctx, int64(1), gomock.Any()).Return(nil)
	f.send("-200")

	verifier.EXPECT().CanUseBoardChat(ctx, targetID).Return(true, nil)
	settings.EXPECT().SetBoardChat(ctx, testChannelID, targetID).Return(nil)
	f.expectSchedule(schedule)
	f.send("-200")
	if _, waiting := f.uc.pending[1]; waiting || !strings.Contains(f.lastText, "сохранён: Ревью") {
		t.Fatalf("unexpected save result: %q, pending: %t", f.lastText, waiting)
	}

	f.expectSchedule(schedule)
	settings.EXPECT().BoardChat(ctx, testChannelID).Return(targetID, nil)
	f.callback(button.CallbackData)
	settings.EXPECT().SetBoardChat(ctx, testChannelID, int64(0)).Return(nil)
	f.expectSchedule(schedule)
	f.callback(f.lastKeyboard()[0][0].CallbackData)
}

func TestBoardNotificationFormatMenu(t *testing.T) {
	f := newMenuFixture(t)
	ctrl := gomock.NewController(t)
	f.uc.EnableMRBoardV2(NewMockboardSettings(ctrl), NewMockboardChatVerifier(ctrl))
	schedule := models.Schedule{ChannelID: testChannelID}

	checkButton := func(mode, label string) {
		t.Helper()
		callback := callbackData(actionBoardNotificationTitle, testChannelID, mode)
		for _, row := range f.lastKeyboard() {
			for _, button := range row {
				if button.CallbackData == callback && button.Text == "↻ Уведомления" && strings.Contains(f.lastText, "Уведомления — "+label) {
					return
				}
			}
		}
		t.Fatalf("missing notification format button %q", label)
	}

	f.expectSchedule(schedule)
	f.callback(callbackData(actionBoard, testChannelID))
	checkButton("on", "минималистичный формат")

	schedule.BoardNotificationTitle = true
	f.repository.EXPECT().SetBoardNotificationTitle(gomock.Any(), testChannelID, true).Return(nil)
	f.expectSchedule(schedule)
	f.callback(callbackData(actionBoardNotificationTitle, testChannelID, "on"))
	checkButton("off", "сервис и название MR")

	schedule.BoardNotificationTitle = false
	f.repository.EXPECT().SetBoardNotificationTitle(gomock.Any(), testChannelID, false).Return(nil)
	f.expectSchedule(schedule)
	f.callback(callbackData(actionBoardNotificationTitle, testChannelID, "off"))
	checkButton("on", "минималистичный формат")
}
