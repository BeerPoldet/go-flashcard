package quizsend

import (
	"context"

	"firebase.google.com/go/v4/messaging"
	fcm "github.com/appleboy/go-fcm"
)

type firebaseMessaging struct {
	client *fcm.Client
}

func newFirebaseMessaging(
	ctx context.Context,
	serviceAccountKeyPath string,
) (*firebaseMessaging, error) {
	client, err := fcm.NewClient(
		ctx,
		fcm.WithCredentialsFile(serviceAccountKeyPath),
	)
	if err != nil {
		return nil, err
	}
	return &firebaseMessaging{
		client: client,
	}, nil
}

func (f *firebaseMessaging) pushNotifications(
	ctx context.Context,
	messages []pushMessage,
) ([]pushResult, error) {
	msgs := make([]*messaging.Message, 0, len(messages))
	for _, m := range messages {
		msgs = append(msgs, &messaging.Message{
			Token: m.token,
			Notification: &messaging.Notification{
				Title: m.title,
				Body:  m.body,
			},
		})
	}
	resp, err := f.client.Send(ctx, msgs...)
	if err != nil {
		return nil, err
	}
	results := make([]pushResult, 0, len(resp.Responses))
	for i, res := range resp.Responses {
		results = append(results, pushResult{
			token: messages[i].token,
			err:   res.Error,
		})
	}
	return results, nil
}
