package server

const (
	MsgOpCreated    = "CREATED"
	MsgOpProcessing = "PROCESSING"
	MsgOpOk         = "OK"
)

type Message struct {
	content                 string
	id                      string
	targetSubjectName       string
	targetInstanceGroupName string
	// targetInstanceName is the preferred consumer of a RETRY_EVENT.
	targetInstanceName  string
	commandType         string
	ResponseOfMessageId string
	isError             bool
	originalMessageId   string
	retrySender         *ConnectedClient
}

func MessageFromPayload(pl Payload) Message {
	// todo: eğer id yoksa hata fırlat
	return Message{
		content:                 pl.Content,
		id:                      pl.MessageId,
		targetSubjectName:       pl.Subject,
		targetInstanceGroupName: pl.InstanceGroup,
		targetInstanceName:      pl.InstanceId,
		commandType:             pl.Command,
		ResponseOfMessageId:     pl.ResponseOfMessageId,
		isError:                 pl.IsError,
		originalMessageId:       pl.OriginalMessageId,
	}
}
