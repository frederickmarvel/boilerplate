package nsqd

import (
	"encoding/json"
	"fmt"

	"github.com/nsqio/go-nsq"
	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/constant"
	"gitlab.com/hmcorp/earn-pool/integration/clog"
	"gitlab.com/hmcorp/go-sdk/utils/constants/debug"
)

type NsqdProducer interface {
	Initialize(host string, port int) NsqdProducer
	Queue(queueName QueueName, message any) error
}

type NsqdProducerImpl struct {
	producer *nsq.Producer
}

func (n *NsqdProducerImpl) Initialize(host string, port int) NsqdProducer {
	conf := nsq.NewConfig()
	producer, err := nsq.NewProducer(fmt.Sprintf("%s:%d", host, port), conf)
	if err != nil {
		fmt.Printf("Initialize Queue Producer Error: %s\n", err.Error())
		clog.SendclogRPC(clog.ClogRPC{
			Event:   constant.ClogEventError,
			Level:   debug.ERROR,
			Title:   "Initialize Queue Producer Error",
			Message: err.Error(),
		}, clog.LogDiscord)
	}

	n.producer = producer

	return n
}

func (n *NsqdProducerImpl) Queue(queueName QueueName, message any) error {
	jsonMsg, err := json.Marshal(message)
	if err != nil {
		fmt.Printf("%s Queue Producer - Queue Error: %s\n", queueName, err.Error())
		clog.SendclogRPC(clog.ClogRPC{
			Event:   constant.ClogEventError,
			Level:   debug.ERROR,
			Title:   fmt.Sprintf("%s Queue Producer - Queue Error", queueName),
			Message: err.Error(),
		}, clog.LogDiscord)
	}

	var topic QueueTopic
	switch queueName {
	case GENERAL:
		topic = QUEUE_TOPIC_GENERAL
	default:
		return fmt.Errorf("unknown queue name: %s", queueName)
	}

	return n.producer.PublishAsync(string(topic), jsonMsg, nil)
}

func NewNsqdProducer() NsqdProducer {
	return &NsqdProducerImpl{}
}
