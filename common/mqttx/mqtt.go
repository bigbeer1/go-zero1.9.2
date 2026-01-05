package mqttx

import (
	"fmt"
	mq "github.com/eclipse/paho.mqtt.golang"
	"github.com/zeromicro/go-zero/core/logx"
	"os"
	"time"
)

type Mqtt struct {
	Host           string          `mapstructure:"host"`
	Port           string          `mapstructure:"port"`
	User           string          `mapstructure:"user"`
	Pass           string          `mapstructure:"pass"`
	ClientId       string          `mapstructure:"mqtt"`
	MqttSubscribes []MqttSubscribe `mapstructure:"mqtt_subscribe"`
}

type MqttSubscribe struct {
	SubscribeData string
	Callback      mq.MessageHandler
}

func (m Mqtt) NewMqttManager(onConn mq.OnConnectHandler) mq.Client {
	opts := mq.NewClientOptions()
	opts.AddBroker(m.Host+":"+m.Port).
		SetUsername(m.User).
		SetPassword(m.Pass).
		SetClientID(m.ClientId).
		SetAutoReconnect(true).
		SetConnectRetry(true).
		SetOrderMatters(false).
		SetOnConnectHandler(onConn).
		SetKeepAlive(60*time.Second).
		SetPingTimeout(2*time.Second).
		SetWill("server_will", "lose_connect", 2, false)

	mqttClient := mq.NewClient(opts)
	if token := mqttClient.Connect(); token.Wait() && token.Error() != nil {
		logx.Errorf("初始化Mqtt客户端失败" + token.Error().Error())
		os.Exit(1)
		return nil
	}

	logx.Info("初始化Mqtt客户端完成")
	return mqttClient
}

func (m Mqtt) OnConnectHandler(c mq.Client) {
	fmt.Println("初始化事件系统")
	for _, mqttSubscribe := range m.MqttSubscribes {
		fmt.Println(mqttSubscribe.SubscribeData)
		if token := c.Subscribe(mqttSubscribe.SubscribeData, 0, mqttSubscribe.Callback); token.Wait() && token.Error() != nil {
			panic("订阅失败" + token.Error().Error())
		}
	}

}

func Producer(client mq.Client, topic string, message []byte) {
	if token := client.Publish(topic, 0, true, message); token.Wait() && token.Error() != nil {
		println("发布消息失败" + token.Error().Error())
	}
}
