package app

import (
	"clonopher/app/burrow"
	"clonopher/app/config"
	"clonopher/app/core"
	"clonopher/internal"

	"path/filepath"
)

func Main() error {
	var err error
	config.Default.App.AppConfigDir, err = internal.SetAppDir()
	if err != nil {
		return err
	}

	loadedDefaultConfig, err = config.Default.Setup(config.Default.App.AppConfigDir)
	if err != nil {
		return err
	}

	err = core.DefaultActions.LoadExistingActions(filepath.Join(config.Default.App.AppConfigDir))
	if err != nil {
		return err
	}

	err = core.ExistingCls.LoadExistingClassifiers(filepath.Join(config.Default.App.AppConfigDir, internal.ClsDirName))
	if err != nil {
		return err
	}

	err = burrow.GlobalStagings.LoadAssetConfig()
	if err != nil {
		return err
	}

	setRootFlags()
	setCliFlags()
	setApiFlags()
	rootCmd.AddCommand(apiCmd, cliCmd)

	if err := rootCmd.Execute(); err != nil {
		return err
	}
	return nil
}
