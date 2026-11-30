package app

import (
	"dibiex/internal/database"
	"github.com/egoist/mygo/ui"
)

func databaseIcon(c *ui.Context, k palette, config database.Config) {
	name, color := "database", k.muted
	switch config.Engine {
	case database.SQLite:
		name, color = "brand-sqlite", ui.Hex("#0f80cc")
		if c.Theme().Dark {
			color = ui.Hex("#74c2e8")
		}
	case database.PostgreSQL:
		name, color = "brand-postgresql", ui.Hex("#336791")
		if c.Theme().Dark {
			color = ui.Hex("#75acd3")
		}
		if config.IsAdobeQueryService() {
			name, color = "adobe-query-service", ui.Hex("#c72c31")
			if c.Theme().Dark {
				color = ui.Hex("#ff7779")
			}
		}
	case database.MySQL:
		name, color = "brand-mysql", ui.Hex("#00758f")
		if c.Theme().Dark {
			color = ui.Hex("#5db6cc")
		}
	case database.BigQuery:
		name, color = "brand-googlebigquery", ui.Hex("#4285f4")
	}
	label := config.EngineLabel()
	ui.Icon(c, controlIcon(name)).Size(16, 16).Shrink(0).TextColor(color).Label(label).Tooltip(label)
}
