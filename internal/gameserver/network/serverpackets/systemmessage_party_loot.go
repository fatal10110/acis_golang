package serverpackets

import "github.com/fatal10110/acis_golang/shared/network/wireconst"

// System messages the other members of a party hear when one of them takes
// loot under the party's loot rule.
const (
	// SystemMessageS1ObtainedS3S2 names the member, the item and its count.
	SystemMessageS1ObtainedS3S2 = wireconst.SystemMessageS1ObtainedS3S2
	// SystemMessageS1ObtainedS2 names the member and the item.
	SystemMessageS1ObtainedS2 = wireconst.SystemMessageS1ObtainedS2
	// SystemMessageS1ObtainedS2S3 names the member, the enchant level and
	// the item.
	SystemMessageS1ObtainedS2S3 = wireconst.SystemMessageS1ObtainedS2S3
	// SystemMessageS1SweptUpS3S2 names the sweeping member, the item and
	// its count.
	SystemMessageS1SweptUpS3S2 = wireconst.SystemMessageS1SweptUpS3S2
	// SystemMessageS1SweptUpS2 names the sweeping member and the item.
	SystemMessageS1SweptUpS2 = wireconst.SystemMessageS1SweptUpS2
)
