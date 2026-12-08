package connector

import (
	"context"
	"testing"

	"go.mau.fi/util/ptr"
	"maunium.net/go/mautrix/bridgev2"
	"maunium.net/go/mautrix/bridgev2/database"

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

	// Merged-caption case: image+caption bridged under PartID="", then image is deleted leaving only text.
	captionOnlyMsg := &libgm.WrappedMessage{
		Message: &gmproto.Message{
			MessageID:     "m1",
			MessageStatus: &gmproto.MessageStatus{Status: gmproto.MessageStatusType_INCOMING_COMPLETE},
			MessageInfo: []*gmproto.MessageInfo{{
				ActionMessageID: ptr.Ptr("txt1"),
				Data: &gmproto.MessageInfo_MessageContent{
					MessageContent: &gmproto.MessageContent{Content: "caption"},
				},
			}},
		},
	}
	makeExistingMerged := func() []*database.Message {
		return []*database.Message{{
			PartID: "",
			Metadata: &MessageMetadata{
				MediaPartID: "media1",
				MediaID:     "mid1",
			},
		}}
	}
	portal := &bridgev2.Portal{Portal: &database.Portal{RoomType: database.RoomTypeDM}}

	editAllow, err := (&MessageUpdateEvent{WrappedMessage: captionOnlyMsg, g: makeClient(false)}).ConvertEdit(context.Background(), portal, nil, makeExistingMerged())
	if err != nil {
		t.Fatalf("ignore=false ConvertEdit error: %v", err)
	}
	if len(editAllow.ModifiedParts) != 1 {
		t.Errorf("ignore=false ModifiedParts=%d, want 1", len(editAllow.ModifiedParts))
	}

	editIgnore, err := (&MessageUpdateEvent{WrappedMessage: captionOnlyMsg, g: makeClient(true)}).ConvertEdit(context.Background(), portal, nil, makeExistingMerged())
	if err != nil {
		t.Fatalf("ignore=true ConvertEdit error: %v", err)
	}
	if len(editIgnore.ModifiedParts) != 0 || len(editIgnore.DeletedParts) != 0 {
		t.Errorf("ignore=true ModifiedParts=%d DeletedParts=%d, want 0/0", len(editIgnore.ModifiedParts), len(editIgnore.DeletedParts))
	}
}
