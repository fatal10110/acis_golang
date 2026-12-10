package main

import (
	"context"
	"path/filepath"

	"github.com/rs/zerolog"
	"go.uber.org/fx"

	"github.com/fatal10110/acis_golang/internal/gameserver/announcement"
	"github.com/fatal10110/acis_golang/internal/gameserver/app"
	gamexml "github.com/fatal10110/acis_golang/internal/gameserver/data/xml"
)

// announcementFile is the datapack's announcements.xml, which keeps the
// server announcements.
func announcementFile(paths app.Paths, log zerolog.Logger) gamexml.AnnouncementFile {
	return gamexml.AnnouncementFile{Path: filepath.Join(paths.DataRoot, "data", "xml", "announcements.xml"), Log: log}
}

// startAnnouncements loads the announcements, starting the automatic
// ones' schedules, and stops every schedule on shutdown.
func startAnnouncements(lc fx.Lifecycle, announcements *announcement.Registry) {
	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			return announcements.Load()
		},
		OnStop: func(context.Context) error {
			announcements.Stop()
			return nil
		},
	})
}
