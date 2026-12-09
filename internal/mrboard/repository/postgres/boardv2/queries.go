package boardv2

const getTargetsQuery = `-- getTargetsQuery
SELECT targets.id, targets.channel_id, targets.chat_id, targets.revision, targets.snapshot,
       targets.message_id, targets.body, channels.board_view, channels.board_text_view, channels.board_notification_title
FROM mr_board_v2_targets AS targets JOIN channels USING (channel_id)
ORDER BY targets.id`

const getChatQuery = `-- getChatQuery
SELECT chat_id FROM mr_board_v2_targets WHERE channel_id = @channel_id`

const checkChatQuery = `-- checkChatQuery
SELECT count(*) FROM channels WHERE channel_id = @chat_id OR linked_chat_id = @chat_id`

const insertChatQuery = `-- insertChatQuery
INSERT INTO mr_board_v2_targets (channel_id, chat_id) VALUES (@channel_id, @chat_id)`

const clearChatQuery = `-- clearChatQuery
DELETE FROM mr_board_v2_targets WHERE channel_id = @channel_id`

const saveObservationQuery = `-- saveObservationQuery
WITH advanced AS (
    UPDATE mr_board_v2_targets SET snapshot = @snapshot, revision = revision + 1
    WHERE id = @id AND revision = @revision
    RETURNING id
), queued AS (
    INSERT INTO mr_board_v2_notifications (target_id, message)
    SELECT advanced.id, messages.message
    FROM advanced CROSS JOIN unnest(@messages::TEXT[]) WITH ORDINALITY AS messages(message, position)
    ORDER BY messages.position
)
SELECT count(*) FROM advanced`

const saveMessageQuery = `-- saveMessageQuery
UPDATE mr_board_v2_targets SET message_id = @message_id, body = @body WHERE id = @id`

const getNotificationsQuery = `-- getNotificationsQuery
SELECT id, message FROM mr_board_v2_notifications WHERE target_id = @id ORDER BY id LIMIT 50`

const deleteNotificationQuery = `-- deleteNotificationQuery
DELETE FROM mr_board_v2_notifications WHERE id = @id`
