package connector

import (
	"testing"

	"maunium.net/go/mautrix/bridgev2"

	"go.mau.fi/mautrix-gmessages/pkg/libgm"
	"go.mau.fi/mautrix-gmessages/pkg/libgm/gmproto"
)

func TestIgnoreRemoteDeletions(t *testing.T) {
	makeClient := func(ignore bool) *GMClient {
		return &GMClient{
			Main: &GMConnector{
				Config: Config{IgnoreRemoteDeletions: ignore},
			},
		}
	}

	for _, status := range []gmproto.ConversationStatus{
		gmproto.ConversationStatus_DELETED,
		gmproto.ConversationStatus_TRASH_FOLDER,
		gmproto.ConversationStatus_SPAM_FOLDER,
	} {
		conv := &gmproto.Conversation{Status: status}
		if got := (&GMChatResync{Conv: conv, g: makeClient(false)}).GetType(); got != bridgev2.RemoteEventChatDelete {
			t.Errorf("ignore=false status=%v: got %v, want RemoteEventChatDelete", status, got)
		}
		if got := (&GMChatResync{Conv: conv, g: makeClient(true)}).GetType(); got != bridgev2.RemoteEventUnknown {
			t.Errorf("ignore=true status=%v: got %v, want RemoteEventUnknown", status, got)
		}
	}

	delMsg := &libgm.WrappedMessage{
		Message: &gmproto.Message{
			MessageStatus: &gmproto.MessageStatus{Status: gmproto.MessageStatusType_MESSAGE_DELETED},
		},
	}
	if got := (&MessageEvent{WrappedMessage: delMsg, g: makeClient(false)}).GetType(); got != bridgev2.RemoteEventMessageRemove {
		t.Errorf("ignore=false MESSAGE_DELETED: got %v, want RemoteEventMessageRemove", got)
	}
	if got := (&MessageEvent{WrappedMessage: delMsg, g: makeClient(true)}).GetType(); got != bridgev2.RemoteEventUnknown {
		t.Errorf("ignore=true MESSAGE_DELETED: got %v, want RemoteEventUnknown", got)
	}
}
