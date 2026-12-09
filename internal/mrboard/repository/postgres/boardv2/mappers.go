package boardv2

import "github.com/passwordhash/cascade-hub-bot/internal/mrboard/models"

func targetToModel(entity targetEntity) models.BoardTarget {
	return models.BoardTarget(entity)
}

func notificationToModel(entity notificationEntity) models.BoardNotification {
	return models.BoardNotification(entity)
}
