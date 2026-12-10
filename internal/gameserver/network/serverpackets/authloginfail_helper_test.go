package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// EncodeAuthLoginFail builds the AuthLoginFail packet for reason as a plain,
// unpooled byte slice.
func EncodeAuthLoginFail(reason LoginFailReason) []byte {
	var w wire.Writer
	layout.EncodeAuthLoginFail(&w, layout.AuthLoginFail{Reason: reason})
	return w.Bytes()
}
