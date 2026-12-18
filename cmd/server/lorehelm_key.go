package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/085410/lorepier/internal/application/service"
	"github.com/085410/lorepier/internal/container"
)

func runLoreHelmProvisioningKey(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: LorePier lorehelm-provisioning-key <pairing-id>")
	}
	if info, err := os.Stdout.Stat(); err != nil || info.Mode()&os.ModeCharDevice != 0 {
		return fmt.Errorf("capture the provisioning key through a private file or pipe")
	}
	db, err := container.OpenLoreHelmPairingDatabase()
	if err != nil {
		return fmt.Errorf("could not open the migrated LorePier database")
	}
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("could not access the LorePier database connection")
	}
	defer sqlDB.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	key, err := service.EnsureLoreHelmProvisioningKey(ctx, db, args[0])
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(os.Stdout, key)
	return err
}
