package wireconst

// LoginFailReason is the reason code sent in an AuthLoginFail packet.
type LoginFailReason int32

// LoginFailSystemErrorTryLater is sent when the login server rejects a
// client's presented session keys as invalid.
const LoginFailSystemErrorTryLater LoginFailReason = 0x01
