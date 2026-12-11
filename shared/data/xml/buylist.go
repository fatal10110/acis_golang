package xml

import (
	"encoding/xml"
	"fmt"

	"github.com/fatal10110/acis_golang/shared/data/xmlread"
	"github.com/fatal10110/acis_golang/shared/model/buylist"
	"github.com/fatal10110/acis_golang/shared/model/item"
)

type buyListFile struct {
	BuyLists []buyListElement `xml:"buyList"`
}

type buyListElement struct {
	Attrs    []xml.Attr        `xml:",any,attr"`
	Products []xmlread.Element `xml:"product"`
}

var buyListShape = shape{children: map[string]shape{
	"buyList": {
		attrs: []string{"id", "npcId"},
		children: map[string]shape{
			"product": {attrs: []string{"id", "price", "restockDelay", "count"}},
		},
	},
}}

// LoadBuyLists parses buyLists.xml and returns buylists keyed by list id.
// If items is non-nil, a product naming an item with no loaded template
// fails the load.
func LoadBuyLists(path string, items *item.Table, opts ...Option) (*buylist.Table, error) {
	var file buyListFile
	if err := newOptions(opts).read(path, &file, buyListShape); err != nil {
		return nil, fmt.Errorf("buy lists: %w", err)
	}
	lists := make([]buylist.List, 0, len(file.BuyLists))
	for _, el := range file.BuyLists {
		a := xmlread.NewValues(xmlread.Fold(el.Attrs), "buylist")
		id := int(a.Int32Literal("id"))
		if err := a.Err(); err != nil {
			return nil, fmt.Errorf("xml: %s: %w", path, err)
		}
		a.Prefix = fmt.Sprintf("buylist %d", id)
		npcID := int(a.Int32Literal("npcId"))
		if err := a.Err(); err != nil {
			return nil, fmt.Errorf("xml: %s: %w", path, err)
		}
		products, err := xmlread.BuildAll(path, el.Products, func(a *xmlread.Values) (buylist.Product, error) {
			return buildBuyListProduct(a, id)
		})
		if err != nil {
			return nil, err
		}
		list := buylist.NewList(id, npcID, products)
		if items != nil {
			for _, p := range list.Products {
				if _, ok := items.Get(p.ItemID); !ok {
					return nil, fmt.Errorf("xml: %s: buylist %d: product item %d has no item template", path, list.ID, p.ItemID)
				}
			}
		}
		lists = append(lists, list)
	}
	return buylist.NewTable(lists), nil
}

// buildBuyListProduct builds one <product> of buylist buyListID. id is
// required; price defaults to 0, restockDelay (minutes) and count to -1.
func buildBuyListProduct(a *xmlread.Values, buyListID int) (buylist.Product, error) {
	a.Prefix = fmt.Sprintf("buylist %d product", buyListID)
	itemID := a.Int32("id")
	if err := a.Err(); err != nil {
		return buylist.Product{}, err
	}
	a.Prefix = fmt.Sprintf("buylist %d product %d", buyListID, itemID)
	price := a.IntDefault("price", 0)
	restockDelay := a.Int64Default("restockDelay", -1)
	maxCount := a.IntDefault("count", -1)
	if err := a.Err(); err != nil {
		return buylist.Product{}, err
	}
	return buylist.NewProduct(buyListID, itemID, price, restockDelay, maxCount), nil
}
