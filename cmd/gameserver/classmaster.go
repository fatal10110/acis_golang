package main

import (
	"github.com/fatal10110/acis_golang/internal/config"
	"github.com/fatal10110/acis_golang/internal/gameserver/app"
	"github.com/fatal10110/acis_golang/internal/gameserver/classmaster"
)

// loadClassMasterConfig reads the npcs.properties class manager settings:
// AllowEntireTree (default false) and ConfigClassMaster, the occupation
// changes offered with their prices and rewards (none when the key is
// absent). A value that does not parse fails boot.
func loadClassMasterConfig(files app.ConfigFiles) (classmaster.Config, error) {
	f := config.NewFields(files.NPCs, "class master")
	entireTree := f.Bool("AllowEntireTree", false)
	if err := f.Err(); err != nil {
		return classmaster.Config{}, err
	}
	line, _ := files.NPCs.Lookup("ConfigClassMaster")
	jobs, err := classmaster.ParseJobs(line)
	if err != nil {
		return classmaster.Config{}, err
	}
	return classmaster.NewConfig(entireTree, jobs), nil
}
