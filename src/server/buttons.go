package server

import (
	"context"
	"encoding/json"

	__ "github.com/devlikeapro/gows/proto"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"
)

// buttonName maps the public button type to the WhatsApp native flow button name.
func buttonName(buttonType string) string {
	switch buttonType {
	case "url":
		return "cta_url"
	case "call":
		return "cta_call"
	case "copy":
		return "cta_copy"
	default:
		return "quick_reply"
	}
}

func (s *Server) SendButtons(ctx context.Context, req *__.ButtonsRequest) (*__.MessageResponse, error) {
	cli, err := s.Sm.Get(req.GetSession().GetId())
	if err != nil {
		return nil, err
	}
	jid, err := types.ParseJID(req.GetJid())
	if err != nil {
		return nil, err
	}

	buttons := make([]*waE2E.InteractiveMessage_NativeFlowMessage_NativeFlowButton, 0, len(req.GetButtons()))
	for _, button := range req.GetButtons() {
		params := map[string]interface{}{
			"display_text": button.GetText(),
			"id":           button.GetId(),
			"disabled":     false,
		}
		switch button.GetType() {
		case "copy":
			params["copy_code"] = button.GetCopyCode()
		case "url":
			params["url"] = button.GetUrl()
			params["merchant_url"] = button.GetUrl()
		case "call":
			params["phone_number"] = button.GetPhoneNumber()
		}
		raw, err := json.Marshal(params)
		if err != nil {
			return nil, err
		}
		buttons = append(buttons, &waE2E.InteractiveMessage_NativeFlowMessage_NativeFlowButton{
			Name:             proto.String(buttonName(button.GetType())),
			ButtonParamsJSON: proto.String(string(raw)),
		})
	}

	interactive := &waE2E.InteractiveMessage{
		InteractiveMessage: &waE2E.InteractiveMessage_NativeFlowMessage_{
			NativeFlowMessage: &waE2E.InteractiveMessage_NativeFlowMessage{
				Buttons:           buttons,
				MessageParamsJSON: proto.String(`{"from":"api"}`),
			},
		},
	}
	if req.GetHeader() != "" {
		interactive.Header = &waE2E.InteractiveMessage_Header{
			Title:              proto.String(req.GetHeader()),
			HasMediaAttachment: proto.Bool(false),
		}
	}
	if req.GetBody() != "" {
		interactive.Body = &waE2E.InteractiveMessage_Body{Text: proto.String(req.GetBody())}
	}
	if req.GetFooter() != "" {
		interactive.Footer = &waE2E.InteractiveMessage_Footer{Text: proto.String(req.GetFooter())}
	}

	message := waE2E.Message{
		ViewOnceMessage: &waE2E.FutureProofMessage{
			Message: &waE2E.Message{
				InteractiveMessage: interactive,
			},
		},
	}

	res, err := cli.SendMessage(ctx, jid, &message, whatsmeow.SendRequestExtra{})
	if err != nil {
		return nil, err
	}

	return &__.MessageResponse{Id: res.Info.ID, Timestamp: res.Info.Timestamp.Unix()}, nil
}
