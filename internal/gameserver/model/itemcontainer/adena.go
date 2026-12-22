package itemcontainer

import "github.com/fatal10110/acis_golang/shared/model/item"

// PayAdena takes count adena from inv. It reports false, taking nothing,
// when inv holds less or the adena cannot be destroyed; a count of 0 or less
// takes nothing and reports true. paid is the adena stack the count came out
// of, nil when nothing was taken. The caller sends its own notices.
func (inv *Inventory) PayAdena(count int) (paid *item.Instance, ok bool) {
	return payAdena(inv, count)
}

// PayAdena is Inventory.PayAdena for a container that queues no
// notifications, such as a warehouse.
func (c *Container) PayAdena(count int) (paid *item.Instance, ok bool) {
	return payAdena(c, count)
}

// adenaHolder is a container adena is paid out of, taken as an interface so
// that an Inventory's destroy queues its notification.
type adenaHolder interface {
	Adena() int
	DestroyByTemplateID(templateID int32, count int) *item.Instance
}

func payAdena(h adenaHolder, count int) (*item.Instance, bool) {
	if count > h.Adena() {
		return nil, false
	}
	if count <= 0 {
		return nil, true
	}
	paid := h.DestroyByTemplateID(item.AdenaID, count)
	return paid, paid != nil
}
