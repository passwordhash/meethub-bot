package usecase

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/passwordhash/cascade-hub-bot/internal/channel/models"
	boardmodels "github.com/passwordhash/cascade-hub-bot/internal/mrboard/models"
)

func (u *ChannelUseCase) EnableMRBoardV2(settings boardSettings, verifier boardChatVerifier) {
	u.boardSettings = settings
	u.boardVerifier = verifier
}

func (u *ChannelUseCase) askBoardChat(ctx context.Context, chatID, channelID int64) error {
	if _, err := u.scheduleForChannel(ctx, channelID); err != nil {
		return u.failChannelAction(ctx, chatID, channelID, err, "Не удалось прочитать настройки канала.")
	}
	target, err := u.boardSettings.BoardChat(ctx, channelID)
	if err != nil {
		return u.failChannelAction(ctx, chatID, channelID, err, "Не удалось прочитать настройки доски MR.")
	}
	u.pending[chatID] = pendingInput{kind: pendingBoardChat, channelID: channelID}
	status := "Доска MR выключена."
	buttons := [][]models.InlineButton{{{Text: "Отмена", CallbackData: callbackData(actionBoard, channelID)}}}
	if target != 0 {
		status = fmt.Sprintf("Чат доски MR: %s.", u.channelName(ctx, target))
		buttons = append([][]models.InlineButton{{{Text: "Выключить доску", CallbackData: callbackData(actionBoardChatClear, channelID)}}}, buttons...)
	}
	return u.telegram.SendKeyboard(ctx, chatID, status+"\nОтправьте числовой ID отдельной группы или канала. Боту нужны права на публикацию и закрепление.", buttons)
}

func (u *ChannelUseCase) saveBoardChat(ctx context.Context, chatID, channelID int64, text string) error {
	target, err := strconv.ParseInt(text, 10, 64)
	if err != nil || target >= 0 {
		return u.telegram.Send(ctx, chatID, "Отправьте отрицательный числовой ID группы или канала.")
	}
	allowed, err := u.boardVerifier.CanUseBoardChat(ctx, target)
	if err != nil || !allowed {
		return u.telegram.Send(ctx, chatID, "Не удалось подтвердить права бота. Проверьте ID и права на публикацию и закрепление, затем отправьте ID снова.")
	}
	err = u.boardSettings.SetBoardChat(ctx, channelID, target)
	if errors.Is(err, boardmodels.ErrBoardChatUnavailable) {
		return u.telegram.Send(ctx, chatID, "Этот чат уже используется. Отправьте ID отдельного чата для доски.")
	}
	if err != nil {
		return u.failChannelAction(ctx, chatID, channelID, err, "Не удалось сохранить чат доски MR.")
	}
	delete(u.pending, chatID)
	return u.sendBoardScreen(ctx, chatID, channelID, fmt.Sprintf("Чат доски MR сохранён: %s. Доска появится после опроса GitLab.", u.channelName(ctx, target)))
}

func (u *ChannelUseCase) clearBoardChat(ctx context.Context, chatID, channelID int64) error {
	if err := u.boardSettings.SetBoardChat(ctx, channelID, 0); err != nil {
		return u.failChannelAction(ctx, chatID, channelID, err, "Не удалось выключить доску MR.")
	}
	return u.sendBoardScreen(ctx, chatID, channelID, "Доска MR выключена. Старое сообщение осталось в прежнем чате.")
}
