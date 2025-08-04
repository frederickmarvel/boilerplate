package nsqd

type QueueName string

const (
	GENERAL QueueName = "general"
)

type QueueTopic string

const (
	QUEUE_TOPIC_GENERAL QueueTopic = "general"
)

const (
	QUEUE_CHANNEL_GENERAL = "execute"
)
