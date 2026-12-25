package cmd

import (
	"testing"

	"github.com/MrPointer/dotfiles/installer/lib/dotfilesmanager"
	"github.com/stretchr/testify/require"
)

func Test_BrewPathPositionValidationAcceptsSupportedValues(t *testing.T) {
	for _, position := range []string{"first", "last"} {
		t.Run(position, func(t *testing.T) {
			require.NoError(t, validateBrewPathPosition(position))
		})
	}
}

func Test_BrewPathPositionValidationRejectsOtherValues(t *testing.T) {
	for _, position := range []string{"", "middle", "First", "LAST", " first"} {
		t.Run("rejects_"+position, func(t *testing.T) {
			err := validateBrewPathPosition(position)

			require.Error(t, err)
			require.Contains(t, err.Error(), "invalid brew-path-position")
		})
	}
}

func Test_DotfilesManagerDataCarriesBrewPathPositionFlagValue(t *testing.T) {
	originalBrewPathPosition := brewPathPosition

	defer func() {
		brewPathPosition = originalBrewPathPosition
	}()

	brewPathPosition = "last"

	var received dotfilesmanager.DotfilesData

	dm := &dotfilesmanager.MoqDotfilesManager{
		InitializeFunc: func(data dotfilesmanager.DotfilesData) error {
			received = data
			return nil
		},
	}

	err := initDotfilesManagerData(dm)

	require.NoError(t, err)

	systemData, ok := received.SystemData.Get()
	require.True(t, ok)
	require.Equal(t, "last", systemData.BrewPathPosition)
}
