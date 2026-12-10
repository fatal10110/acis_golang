package wireconst

// WarehouseType identifies which warehouse tab the client displays.
type WarehouseType uint16

const (
	// WarehousePrivate is a player's private warehouse.
	WarehousePrivate WarehouseType = 1
	// WarehouseClan is a clan warehouse.
	WarehouseClan WarehouseType = 2
	// WarehouseCastle is a castle warehouse.
	WarehouseCastle WarehouseType = 3
	// WarehouseFreight is freight storage.
	WarehouseFreight WarehouseType = 4
)
