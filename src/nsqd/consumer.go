package nsqd

import (
	"fmt"
	"time"

	"github.com/nsqio/go-nsq"
	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/constant"
	"gitlab.com/hmcorp/earn-pool/integration/clog"
	"gitlab.com/hmcorp/go-sdk/utils/constants/debug"
)

type NsqdConsumer interface {
	InitConsumer(nsqLkHost string, nsqLkPort int, queueName QueueName, handler nsq.Handler)
}

type NsqdConsumerImpl struct {
	queueTopic   QueueTopic
	queueChannel string
}

func (n *NsqdConsumerImpl) InitConsumer(nsqLkHost string, nsqLkPort int, queueName QueueName, handler nsq.Handler) {
	switch queueName {
	case GENERAL:
		n.queueTopic = QUEUE_TOPIC_GENERAL
		n.queueChannel = QUEUE_CHANNEL_GENERAL
	default:
		fmt.Println("Unknown queue name:", queueName)
	}

	conf := nsq.NewConfig()
	conf.MaxAttempts = 1
	conf.MsgTimeout = 10 * time.Second
	conf.MaxInFlight = 2000
	consumer, err := nsq.NewConsumer(string(n.queueTopic), n.queueChannel, conf)
	if err != nil {
		fmt.Println(err, queueName, "NEW CONSUMER ERR")
		clog.SendclogRPC(clog.ClogRPC{
			Event:   constant.ClogEventError,
			Level:   debug.ERROR,
			Title:   fmt.Sprintf("%s Queue Consumer Error", queueName),
			Message: err.Error(),
		}, clog.LogDiscord)
		time.Sleep(5 * time.Second)
		n.InitConsumer(nsqLkHost, nsqLkPort, queueName, handler)
		return
	}
	consumer.AddConcurrentHandlers(handler, 10)
	go func() {
		select {
		case <-consumer.StopChan:
			fmt.Println("Consumer StopChan")
			time.Sleep(5 * time.Second)
			n.InitConsumer(nsqLkHost, nsqLkPort, queueName, handler)
		}
	}()

	err = consumer.ConnectToNSQLookupd(fmt.Sprintf("%s:%d", nsqLkHost, nsqLkPort))
	if err != nil {
		fmt.Println(err, queueName, "CONNECT TO NSQLOOKUPD ERR")
	}

	// Monitoring
	go func() {
		for {
			select {
			case <-time.After(5 * time.Second):
				if consumer.IsStarved() {
					clog.SendclogRPC(clog.ClogRPC{
						Event:   constant.ClogEventWarning,
						Level:   debug.WARNING,
						Title:   fmt.Sprintf("%s Queue Consumer Starved", queueName),
						Message: "Consumer is starved",
					}, clog.LogDiscord)
					_ = consumer.DisconnectFromNSQLookupd(fmt.Sprintf("%s:%d", nsqLkHost, nsqLkPort))
					time.Sleep(5 * time.Second)
					n.InitConsumer(nsqLkHost, nsqLkPort, queueName, handler)
					return
				}
			}
		}
	}()
}

func NewNsqdConsumer() NsqdConsumer {
	return &NsqdConsumerImpl{}
}
