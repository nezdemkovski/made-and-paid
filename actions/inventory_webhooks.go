package actions

import (
	"context"
	"fmt"

	"go.laravel.com/db"

	"app/models"
)

type inventoryChange struct {
	event   models.WebhookEvent
	itemID  int64
	move    *models.InventoryMove
	removed *models.InventoryItem
}

type inventoryChanges []inventoryChange

func (c *inventoryChanges) item(event models.WebhookEvent, id int64) {
	*c = append(*c, inventoryChange{event: event, itemID: id})
}

func (c *inventoryChanges) move(event models.WebhookEvent, m models.InventoryMove) {
	*c = append(*c, inventoryChange{event: event, itemID: m.InventoryItemID, move: &m})
}

func (c *inventoryChanges) remove(items []models.InventoryItem) {
	for _, item := range items {
		*c = append(*c, inventoryChange{event: models.WebhookInventoryItemRemoved, itemID: item.ID, removed: &item})
	}
}

func (c inventoryChanges) send(ctx context.Context, accountID int64) error {
	if len(c) == 0 {
		return nil
	}
	hooks, err := db.Table("webhooks").Select("id", "events").WhereEq("account_id", accountID).WhereEq("active", true).OrderBy("id").Get[models.Webhook](ctx)
	if err != nil || len(hooks) == 0 {
		return err
	}
	subscribers := map[models.WebhookEvent][]models.Webhook{}
	for _, h := range hooks {
		for _, e := range h.Events.V {
			subscribers[e] = append(subscribers[e], h)
		}
	}
	items := map[int64]InventoryItemView{}
	var ids []int64
	for _, change := range c {
		if len(subscribers[change.event]) == 0 {
			continue
		}
		if change.removed != nil {
			row := inventoryRow{InventoryItem: *change.removed}
			row.PrivateNote = nil
			items[change.itemID] = row.view(ctx)
		} else {
			ids = append(ids, change.itemID)
		}
	}
	if len(ids) > 0 {
		rows, err := inventoryRows(ctx, accountID).WhereIn("id", ids).Get[inventoryRow](ctx)
		if err != nil {
			return err
		}
		for _, row := range rows {
			row.PrivateNote = nil
			items[row.ID] = row.view(ctx)
		}
	}
	for _, change := range c {
		targets := subscribers[change.event]
		if len(targets) == 0 {
			continue
		}
		item, ok := items[change.itemID]
		if !ok {
			return fmt.Errorf("missing inventory item %d for %s", change.itemID, change.event)
		}
		var body any = item
		if change.move != nil {
			body = moveSnapshot(*change.move, item)
		}
		if err := dispatchWebhooks(ctx, accountID, targets, change.event, nil, body); err != nil {
			return err
		}
	}
	return nil
}
