package quizsend

type firebaseMessaging struct{}

func newFirebaseMessaging() *firebaseMessaging {
	return &firebaseMessaging{}
}

func (f *firebaseMessaging) pushNotification() {
}
