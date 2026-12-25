package cmd

import (
	"context"
	"fmt"
	"os"
	"path"
	"path/filepath"

	"github.com/MrPointer/dotfiles/installer/cli"
	"github.com/MrPointer/dotfiles/installer/lib/apt"
	"github.com/MrPointer/dotfiles/installer/lib/brew"
	"github.com/MrPointer/dotfiles/installer/lib/compatibility"
	"github.com/MrPointer/dotfiles/installer/lib/dnf"
	"github.com/MrPointer/dotfiles/installer/lib/dotfilesmanager"
	"github.com/MrPointer/dotfiles/installer/lib/dotfilesmanager/chezmoi"
	"github.com/MrPointer/dotfiles/installer/lib/gpg"
	"github.com/MrPointer/dotfiles/installer/lib/packageresolver"
	"github.com/MrPointer/dotfiles/installer/lib/pkgmanager"
	"github.com/MrPointer/dotfiles/installer/lib/shell"
	"github.com/MrPointer/dotfiles/installer/lib/toolsinstaller"
	"github.com/MrPointer/dotfiles/installer/utils/logger"
	"github.com/MrPointer/dotfiles/installer/utils/privilege"
	"github.com/samber/mo"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// Supported values of the brew-path-position flag.
const (
	brewPathPositionFirst = "first"
	brewPathPositionLast  = "last"
)

// Options and flags for the install command.
var (
	workEnvironment bool
	workName        string
	workEmail       string
	shellName       string
	shellSource     string
	installBrew     bool

	brewPathPosition string

	gitCloneProtocol     string
	gitBranch            string
	verbose              bool
	installPrerequisites bool
	installTools         bool
	prepareOnly          bool
)

// global variables for the command execution context.
var (
	globalPackageManager pkgmanager.PackageManager = nil // set later based on passed flags
	globalBrewPath       string                          // path to brew binary, set if brew is installed/used
	globalSysInfo        compatibility.SystemInfo        // system information, set after compatibility check
)

// output variables stored in global context
var (
	selectedGpgKey string
)

// installCmd represents the install command.
var installCmd = &cobra.Command{
	Use:   "install",
	Short: "Install dotfiles",
	Run: func(cmd *cobra.Command, args []string) {
		// Use the global logger (already configured with proper progress/verbosity settings)
		installLogger := cliLogger

		// Reject invalid flag values before anything on the system is changed.
		err := validateBrewPathPosition(brewPathPosition)
		if err != nil {
			installLogger.Error("%v", err)
			os.Exit(1)
		}

		// Get basic system info first to determine if we need to install Homebrew early
		osDetector := compatibility.NewDefaultOSDetector()
		basicSysInfo, err := osDetector.DetectSystem()
		if err != nil {
			installLogger.Error("Failed to get basic system information: %v", err)
			os.Exit(1)
		}

		// For macOS, install Homebrew BEFORE checking prerequisites if requested
		// This solves the chicken-and-egg problem where we need Homebrew to install prerequisites
		if basicSysInfo.OSName == "darwin" && installBrew {
			brewPath, err := installHomebrew(basicSysInfo, installLogger)
			if err != nil {
				installLogger.Error("Failed to install Homebrew: %v", err)
				os.Exit(1)
			}
			globalBrewPath = brewPath
			globalPackageManager = brew.NewBrewPackageManager(installLogger, globalCommander, globalOsManager, brewPath, GetDisplayMode())
		}

		// Check system compatibility and get system info.
		config := GetCompatibilityConfig()

		// Now check system compatibility and get full system info including prerequisites
		sysInfo, err := compatibility.CheckCompatibilityWithDetector(config, osDetector, globalOsManager)
		if err != nil {
			if handlePrerequisiteInstallation(sysInfo, installLogger) {
				// Prerequisites were installed, re-check compatibility
				sysInfo, err = compatibility.CheckCompatibility(config, globalOsManager)
				if err != nil {
					HandleCompatibilityError(err, sysInfo, installLogger)
				}
			} else {
				HandleCompatibilityError(err, sysInfo, installLogger)
			}
		}
		globalSysInfo = sysInfo
		installLogger.Success("System compatibility check passed")

		// Install Homebrew for non-macOS systems or if not already installed
		if installBrew && (basicSysInfo.OSName != "darwin" || globalPackageManager == nil) {
			brewPath, err := installHomebrew(sysInfo, installLogger)
			if err != nil {
				installLogger.Error("Failed to install Homebrew: %v", err)
				os.Exit(1)
			}
			globalBrewPath = brewPath
			globalPackageManager = brew.NewBrewPackageManager(installLogger, globalCommander, globalOsManager, brewPath, GetDisplayMode())
		}

		if err := installShell(installLogger); err != nil {
			installLogger.Error("Failed to install shell: %v", err)
			os.Exit(1)
		}

		if err := setupGpgKeys(installLogger); err != nil {
			installLogger.Error("Failed to setup GPG keys: %v", err)
			os.Exit(1)
		}

		if err := setupDotfilesManager(installLogger); err != nil {
			installLogger.Error("Failed to setup dotfiles manager: %v", err)
			os.Exit(1)
		}

		if shouldInstallOptionalTools(prepareOnly, installTools) {
			if err := installOptionalTools(installLogger); err != nil {
				installLogger.Warning("Failed to install optional tools: %v", err)
			}
		}

		installLogger.Success("Installation completed successfully")
	},
}

// validateBrewPathPosition checks that the given brew-path-position value is supported.
func validateBrewPathPosition(position string) error {
	switch position {
	case brewPathPositionFirst, brewPathPositionLast:
		return nil
	default:
		return fmt.Errorf("invalid brew-path-position value: %s (must be 'first' or 'last')", position)
	}
}

// createNativePackageManager creates the native package manager for the OS (apt, dnf, etc).
func createNativePackageManager(osName, distroName string) pkgmanager.PackageManager {
	switch osName {
	case "linux":
		switch distroName {
		case "ubuntu", "debian":
			return apt.NewAptPackageManager(cliLogger, globalCommander, globalOsManager, privilege.NewDefaultEscalator(cliLogger, globalCommander, globalProgramQuery), GetDisplayMode())
		case "fedora", "centos", "rhel":
			return dnf.NewDnfPackageManager(cliLogger, globalCommander, globalOsManager, privilege.NewDefaultEscalator(cliLogger, globalCommander, globalProgramQuery), GetDisplayMode())
		default:
			cliLogger.Warning("Unsupported Linux distribution for automatic package installation: %s", distroName)
			return nil
		}
	case "darwin":
		// macOS doesn't have a native package manager
		return nil
	default:
		cliLogger.Warning("Unsupported operating system for automatic package installation: %s", osName)
		return nil
	}
}

// createPackageManagerForSystem creates the appropriate package manager for the current system.
func createPackageManagerForSystem(sysInfo *compatibility.SystemInfo) pkgmanager.PackageManager {
	// If we already have a global package manager set up (e.g., Homebrew installed early for macOS), use it
	if globalPackageManager != nil {
		return globalPackageManager
	}

	switch sysInfo.OSName {
	case "linux":
		switch sysInfo.DistroName {
		case "ubuntu", "debian":
			return apt.NewAptPackageManager(cliLogger, globalCommander, globalOsManager, privilege.NewDefaultEscalator(cliLogger, globalCommander, globalProgramQuery), GetDisplayMode())
		case "fedora", "centos", "rhel":
			return dnf.NewDnfPackageManager(cliLogger, globalCommander, globalOsManager, privilege.NewDefaultEscalator(cliLogger, globalCommander, globalProgramQuery), GetDisplayMode())
		default:
			cliLogger.Warning("Unsupported Linux distribution for automatic package installation: %s", sysInfo.DistroName)
			return nil
		}
	case "darwin":
		brewPath, err := brew.DetectBrewPath(sysInfo, "")
		if err != nil {
			cliLogger.Error("Failed to detect Homebrew path: %v", err)
			return nil
		}
		return brew.NewBrewPackageManager(cliLogger, globalCommander, globalOsManager, brewPath, GetDisplayMode())
	default:
		cliLogger.Warning("Unsupported operating system for automatic package installation: %s", sysInfo.OSName)
		return nil
	}
}

// createPackageResolverForSystem creates a package resolver for the given system.
func createPackageResolverForSystem(packageManager pkgmanager.PackageManager, sysInfo *compatibility.SystemInfo) *packageresolver.Resolver {
	// Load package mappings
	mappings, err := packageresolver.LoadPackageMappings(viper.GetViper(), "")
	if err != nil {
		return nil
	}

	// Create and return resolver
	resolver, err := packageresolver.NewResolver(mappings, packageManager, sysInfo)
	if err != nil {
		return nil
	}

	return resolver
}

// handlePrerequisiteInstallation handles automatic installation of missing prerequisites.
// Returns true if prerequisites were installed and compatibility should be re-checked.
func handlePrerequisiteInstallation(sysInfo compatibility.SystemInfo, log logger.Logger) bool {
	// Only attempt installation if we have missing prerequisites and the flag is set
	if len(sysInfo.Prerequisites.Missing) == 0 {
		return false
	}

	// Create package manager for this system
	packageManager := createPackageManagerForSystem(&sysInfo)
	if packageManager == nil {
		log.Warning("Cannot install prerequisites automatically on this system")
		return false
	}

	var prerequisitesToInstall []string

	// In non-interactive mode, or if explicitly requested, install all missing prerequisites automatically
	if IsNonInteractive() || installPrerequisites {
		prerequisitesToInstall = sysInfo.Prerequisites.Missing
		log.StartProgress("Installing missing prerequisites automatically")
	} else {
		// In interactive mode, let user select which prerequisites to install
		prerequisiteSelector := cli.NewDefaultPrerequisiteSelector(plainFlag)

		// Convert compatibility.PrerequisiteDetail to cli.PrerequisiteDetail
		cliDetails := make(map[string]cli.PrerequisiteDetail)
		for name, detail := range sysInfo.Prerequisites.Details {
			cliDetails[name] = cli.PrerequisiteDetail{
				Name:        detail.Name,
				Available:   detail.Available,
				Command:     detail.Command,
				Description: detail.Description,
				InstallHint: detail.InstallHint,
			}
		}

		selectedPrerequisites, err := prerequisiteSelector.SelectPrerequisites(
			sysInfo.Prerequisites.Missing,
			cliDetails,
		)
		if err != nil {
			log.Error("Failed to select prerequisites: %v", err)
			return false
		}

		if len(selectedPrerequisites) == 0 {
			log.Info("No prerequisites selected for installation")
			return false
		}

		prerequisitesToInstall = selectedPrerequisites
		log.StartProgress(fmt.Sprintf("Installing %d selected prerequisites", len(selectedPrerequisites)))
	}

	// Install each selected prerequisite
	installed := false

	// Create package resolver to get proper package info including types
	resolver := createPackageResolverForSystem(packageManager, &sysInfo)
	if resolver == nil {
		log.Warning("Cannot resolve package information for this system")
		return false
	}

	for _, name := range prerequisitesToInstall {
		if detail, exists := sysInfo.Prerequisites.Details[name]; exists {
			log.StartProgress(fmt.Sprintf("Installing %s", detail.Description))

			// Resolve the prerequisite to get proper package name and type
			resolvedPackage, err := resolver.Resolve(name, "")
			if err != nil {
				log.FailProgress(fmt.Sprintf("Failed to resolve package %s", name), err)
				return false
			}

			// Create package info with resolved name and type
			packageInfo := pkgmanager.NewRequestedPackageInfoWithType(
				resolvedPackage.Name,
				resolvedPackage.Type,
				resolvedPackage.VersionConstraints)

			err = packageManager.InstallPackage(packageInfo)
			if err != nil {
				log.FailProgress(fmt.Sprintf("Failed to install %s", detail.Description), err)
				return false
			}

			log.FinishProgress(fmt.Sprintf("%s installed successfully", detail.Description))
			installed = true
		}
	}

	if installed {
		log.FinishProgress("Prerequisites installation completed")
		return true
	}

	return false
}

// installHomebrew installs Homebrew if not already installed.
func installHomebrew(sysInfo compatibility.SystemInfo, log logger.Logger) (string, error) {
	log.StartProgress("Setting up Homebrew")

	// Create BrewInstaller using the new API.
	installer := brew.NewBrewInstaller(brew.Options{
		SystemInfo:  &sysInfo,
		Logger:      cliLogger,
		Commander:   globalCommander,
		HTTPClient:  globalHttpClient,
		OsManager:   globalOsManager,
		Fs:          globalFilesystem,
		DisplayMode: GetDisplayMode(),
	})

	log.StartProgress("Checking Homebrew availability")
	isAvailable, err := installer.IsAvailable()
	if err != nil {
		log.FailProgress("Failed to check Homebrew availability", err)
		return "", err
	}

	if isAvailable {
		log.FinishProgress("Homebrew is already available")

		log.Debug("Detecting Homebrew path")
		brewPath, err := brew.DetectBrewPath(&sysInfo, "")
		if err != nil {
			log.FailProgress("Failed to detect Homebrew path", err)
			return "", err
		}
		log.Debug("Homebrew path detected: %s", brewPath)

		log.Debug("Updating PATH environment variable with Homebrew binaries")
		// Although Homebrew is already installed, we still need to update the PATH environment variable,
		// because it may not be set correctly.
		err = brew.UpdatePathWithBrewBinaries(brewPath)
		if err != nil {
			log.FailProgress("Failed to update PATH with Homebrew binaries", err)
			return "", err
		}
		log.Debug("PATH updated with Homebrew binaries")

		log.FinishProgress("Homebrew is ready")
		return brewPath, nil
	}
	log.FinishProgress("Homebrew not found")

	log.StartProgress("Installing Homebrew")
	if err := installer.Install(); err != nil {
		log.FailProgress("Failed to install Homebrew", err)
		return "", err
	}
	log.FinishProgress("Homebrew installation completed")

	log.Debug("Detecting Homebrew path after installation")
	brewPath, err := brew.DetectBrewPath(&sysInfo, "")
	if err != nil {
		log.FailProgress("Failed to detect Homebrew path after installation", err)
		return "", err
	}
	log.Debug("Homebrew path detected: %s", brewPath)

	log.FinishProgress("Homebrew setup completed")
	return brewPath, nil
}

// resolveShellInstallStrategy determines which package manager and shell resolver to use
// based on the shellSource flag and system configuration.
func resolveShellInstallStrategy() (pkgmanager.PackageManager, shell.ShellResolver, error) {
	source := shell.ShellSource(shellSource)

	// Validate the shell source value
	switch source {
	case shell.ShellSourceAuto, shell.ShellSourceBrew, shell.ShellSourceSystem:
		// valid
	default:
		return nil, nil, fmt.Errorf("invalid shell-source value: %s (must be 'auto', 'brew', or 'system')", shellSource)
	}

	// Create resolver
	// Note: globalBrewPath is the full path to brew binary (e.g., /home/linuxbrew/.linuxbrew/bin/brew)
	// But resolver needs the brew prefix (e.g., /home/linuxbrew/.linuxbrew)
	brewPrefix := ""
	if globalBrewPath != "" {
		// Extract prefix from /path/to/prefix/bin/brew -> /path/to/prefix
		brewPrefix = filepath.Dir(filepath.Dir(globalBrewPath))
	}

	resolver := shell.NewDefaultShellResolver(
		shellName,
		source,
		brewPrefix,
		globalSysInfo.OSName,
		globalOsManager,
		globalFilesystem,
		cliLogger,
	)

	// Determine package manager based on source
	var pkgMgr pkgmanager.PackageManager

	switch source {
	case shell.ShellSourceBrew:
		if globalBrewPath == "" {
			return nil, nil, fmt.Errorf("shell-source is 'brew' but homebrew is not installed")
		}
		pkgMgr = brew.NewBrewPackageManager(cliLogger, globalCommander, globalOsManager, globalBrewPath, GetDisplayMode())

	case shell.ShellSourceSystem:
		pkgMgr = createNativePackageManager(globalSysInfo.OSName, globalSysInfo.DistroName)
		if pkgMgr == nil {
			return nil, nil, fmt.Errorf("no native package manager available for this system")
		}

	case shell.ShellSourceAuto:
		// Try brew first if available
		if globalBrewPath != "" {
			pkgMgr = brew.NewBrewPackageManager(cliLogger, globalCommander, globalOsManager, globalBrewPath, GetDisplayMode())
		} else {
			// Fall back to native package manager
			pkgMgr = createNativePackageManager(globalSysInfo.OSName, globalSysInfo.DistroName)
			if pkgMgr == nil {
				return nil, nil, fmt.Errorf("no package manager available (neither brew nor native)")
			}
		}
	}

	return pkgMgr, resolver, nil
}

func installShell(log logger.Logger) error {
	log.StartProgress(fmt.Sprintf("Setting up %s shell", shellName))

	// Resolve shell install strategy based on --shell-source flag
	pkgMgr, resolver, err := resolveShellInstallStrategy()
	if err != nil {
		log.FailProgress("Failed to resolve shell install strategy", err)
		return err
	}

	// Create privilege escalator for shell operations
	escalator := privilege.NewDefaultEscalator(log, globalCommander, globalProgramQuery)

	// Create shell changer with resolver
	shellChanger := shell.NewDefaultShellChanger(
		shellName,
		resolver,
		log,
		globalOsManager,
		escalator,
	)

	shellInstaller := shell.NewDefaultShellInstaller(shellName, resolver, pkgMgr, shellChanger, log)

	log.StartProgress(fmt.Sprintf("Checking %s shell availability", shellName))
	isAvailable, err := shellInstaller.IsAvailable()
	if err != nil {
		log.FailProgress(fmt.Sprintf("Failed to check %s shell availability", shellName), err)
		return err
	}

	if !isAvailable {
		log.FinishProgress(fmt.Sprintf("%s shell not found", shellName))

		log.StartProgress(fmt.Sprintf("Installing %s shell", shellName))
		if err := shellInstaller.Install(context.TODO()); err != nil {
			log.FailProgress(fmt.Sprintf("Failed to install %s shell", shellName), err)
			return err
		}
		log.FinishProgress(fmt.Sprintf("%s shell installed successfully", shellName))
	} else {
		log.FinishProgress(fmt.Sprintf("%s shell is already available", shellName))
	}

	// Set shell as default (regardless of whether we just installed it or it was already available)
	log.StartProgress(fmt.Sprintf("Setting %s as default shell", shellName))
	if err := shellInstaller.SetAsDefault(context.TODO()); err != nil {
		log.FailProgress(fmt.Sprintf("Failed to set %s as default shell", shellName), err)
		return err
	}
	log.FinishProgress(fmt.Sprintf("%s set as default shell", shellName))

	log.FinishProgress(fmt.Sprintf("%s shell setup completed", shellName))
	return nil
}

func setupGpgKeys(log logger.Logger) error {
	err := installGpgClient(log)
	if err != nil {
		return err
	}

	if IsNonInteractive() {
		log.Warning("Skipping GPG key setup in non-interactive mode - You will need to set them up manually")
		return nil
	}

	log.StartProgress("Setting up GPG keys")

	gpgClient := gpg.NewDefaultGpgClient(
		globalOsManager,
		globalFilesystem,
		globalCommander,
		cliLogger,
	)

	log.StartProgress("Checking for existing GPG keys")
	existingKeys, err := gpgClient.ListAvailableKeys()
	if err != nil {
		log.FailProgress("Failed to list available GPG keys", err)
		return err
	}
	log.FinishProgress("GPG keys check completed")

	if len(existingKeys) == 0 {
		log.StartInteractiveProgress("Creating new GPG key pair")
		keyId, err := gpgClient.CreateKeyPair()
		if err != nil {
			log.FailInteractiveProgress("Failed to create GPG key pair", err)
			return err
		}
		selectedGpgKey = keyId
		log.FinishInteractiveProgress("GPG key pair created successfully")
	} else {
		log.StartInteractiveProgress("Selecting GPG key from existing keys")
		gpgSelector := cli.NewDefaultGpgKeySelector(plainFlag)
		selectedKey, err := gpgSelector.SelectKey(existingKeys)
		if err != nil {
			log.FailInteractiveProgress("Failed to select GPG key", err)
			return err
		}
		selectedGpgKey = selectedKey
		log.FinishInteractiveProgress("GPG key selected successfully")
	}

	log.FinishProgress("GPG keys set up successfully")
	return nil
}

// installGpgClient installs the GPG client if not already available.
func installGpgClient(log logger.Logger) error {
	log.StartProgress("Setting up GPG client")

	// Create GpgClientInstaller using the new API.
	installer := gpg.NewGpgInstaller(
		log,
		globalCommander,
		globalOsManager,
		globalPackageManager,
	)

	log.StartProgress("Checking GPG client availability")
	isAvailable, err := installer.IsAvailable()
	if err != nil {
		log.FailProgress("Failed to check GPG client availability", err)
		return err
	}

	if isAvailable {
		log.FinishProgress("GPG client is already available")
		log.FinishProgress("GPG client is ready")
		return nil
	}
	log.FinishProgress("GPG client not found")

	log.StartProgress("Installing GPG client")
	if err := installer.Install(context.TODO()); err != nil {
		log.FailProgress("Failed to install GPG client", err)
		return err
	}
	log.FinishProgress("GPG client installed successfully")

	log.FinishProgress("GPG client setup completed")
	return nil
}

func setupDotfilesManager(log logger.Logger) error {
	log.StartProgress("Setting up dotfiles manager")

	dm, err := chezmoi.TryStandardChezmoiManager(log, globalFilesystem, globalOsManager, globalCommander, globalPackageManager, globalHttpClient, GetDisplayMode(), chezmoi.DefaultGitHubUsername, gitCloneProtocol == "ssh", gitBranch)
	if err != nil {
		log.FailProgress("Failed to create dotfiles manager", err)
		return err
	}

	return runDotfilesManagerSetup(log, dm, prepareOnly)
}

// shouldInstallOptionalTools reports whether the optional tools step runs.
// A prepare-only install runs it only when tools were explicitly requested.
func shouldInstallOptionalTools(prepareOnlyMode, installToolsRequested bool) bool {
	return !prepareOnlyMode || installToolsRequested
}

// runDotfilesManagerSetup installs the dotfiles manager, writes its data, and applies the dotfiles.
// In prepare-only mode it stops after the data is written and does not apply the dotfiles.
func runDotfilesManagerSetup(log logger.Logger, dm dotfilesmanager.DotfilesManager, prepareOnlyMode bool) error {
	log.StartProgress("Installing dotfiles manager")
	err := dm.Install()
	if err != nil {
		log.FailProgress("Failed to install dotfiles manager", err)
		return err
	}
	log.FinishProgress("Dotfiles manager installed successfully")

	log.StartProgress("Initializing dotfiles manager data")
	if err := initDotfilesManagerData(dm); err != nil {
		log.FailProgress("Failed to initialize dotfiles manager data", err)
		return err
	}
	log.FinishProgress("Dotfiles manager data initialized successfully")

	if prepareOnlyMode {
		return log.FinishProgress("Dotfiles manager prepared; skipping dotfiles application (--prepare-only)")
	}

	log.StartProgress("Applying dotfiles configuration")
	if err := dm.Apply(); err != nil {
		log.FailProgress("Failed to apply dotfiles configuration", err)
		return err
	}
	log.FinishProgress("Dotfiles configuration applied successfully")

	log.FinishProgress("Dotfiles manager setup completed successfully")
	return nil
}

func initDotfilesManagerData(dm dotfilesmanager.DotfilesManager) error {
	dotfiles_data := dotfilesmanager.DotfilesData{
		FirstName: "Timor",
		LastName:  "Gruber",
		Email:     "timor.gruber@gmail.com",
		SystemData: mo.Some(dotfilesmanager.DotfilesSystemData{
			Shell:            shellName,
			BrewPathPosition: brewPathPosition,
		}),
	}

	if workEnvironment {
		work_data := dotfilesmanager.DotfilesWorkEnvData{
			WorkName:  workName,
			WorkEmail: workEmail,
		}
		dotfiles_data.WorkEnv = mo.Some(work_data)

		userHomeDir, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		generic_work_dotfiles_dir := path.Join(userHomeDir, ".work")

		dotfiles_data.SystemData = dotfiles_data.SystemData.Map(func(value dotfilesmanager.DotfilesSystemData) (dotfilesmanager.DotfilesSystemData, bool) {
			value.GenericWorkProfile = mo.Some(path.Join(generic_work_dotfiles_dir, "profile"))
			value.SpecificWorkProfile = mo.Some(path.Join(generic_work_dotfiles_dir, workName, "profile"))
			return value, true
		})
	}

	if selectedGpgKey != "" {
		dotfiles_data.GpgSigningKey = mo.Some(selectedGpgKey)
	}

	return dm.Initialize(dotfiles_data)
}

// installOptionalTools installs optional CLI tools after dotfiles setup completes.
// This function is non-fatal - it logs warnings for failures but never aborts the overall install.
func installOptionalTools(log logger.Logger) error {
	// Load tools configuration with a fresh viper instance
	log.StartProgress("Loading optional tools configuration")
	toolsCfg, err := toolsinstaller.LoadToolsConfig(viper.New(), toolsConfigFile)
	if err != nil {
		log.FailProgress("Failed to load tools configuration", err)
		return err
	}

	if len(toolsCfg.Tools) == 0 {
		log.FinishProgress("No optional tools configured")
		return nil
	}

	// Create package manager and resolver
	pm := createPackageManagerForSystem(&globalSysInfo)
	if pm == nil {
		log.FailProgress("No package manager available for optional tools", nil)
		return fmt.Errorf("no package manager available")
	}

	resolver := createPackageResolverForSystem(pm, &globalSysInfo)
	if resolver == nil {
		log.FailProgress("Cannot resolve package information for optional tools", nil)
		return fmt.Errorf("cannot resolve package information")
	}

	// Pre-filter tools: only keep tools that can be resolved
	var availableTools []string
	toolDetails := make(map[string]cli.ToolDetail)

	for _, tool := range toolsCfg.Tools {
		_, err := resolver.Resolve(tool.Name, "")
		if err == nil {
			availableTools = append(availableTools, tool.Name)
			toolDetails[tool.Name] = cli.ToolDetail{
				Name:        tool.Name,
				Description: tool.Description,
			}
		} else {
			log.Debug("Tool %s not available: %v", tool.Name, err)
		}
	}
	log.FinishProgress(fmt.Sprintf("Found %d available optional tools", len(availableTools)))

	if len(availableTools) == 0 {
		return nil
	}

	var toolsToInstall []string

	// Determine which tools to install based on mode
	if installTools {
		// Auto-install all available tools
		toolsToInstall = availableTools
	} else if !IsNonInteractive() {
		// Interactive mode: show selector
		log.StartInteractiveProgress("Selecting optional tools to install")

		selector := cli.NewDefaultToolSelector(plainFlag)
		selected, err := selector.SelectTools(availableTools, toolDetails)
		if err != nil {
			log.FinishInteractiveProgress("Tool selection cancelled or failed")
			return nil
		}

		log.FinishInteractiveProgress("Tool selection completed")

		if len(selected) == 0 {
			return nil
		}

		toolsToInstall = selected
	} else {
		// Non-interactive without --install-tools flag: skip entirely
		log.Info("Skipping optional tools in non-interactive mode (use --install-tools to enable)")
		return nil
	}

	// Install selected tools
	log.StartPersistentProgress(fmt.Sprintf("Installing %d optional tools", len(toolsToInstall)))

	installer := toolsinstaller.NewToolsInstaller(resolver, pm, log)
	results := installer.InstallTools(toolsToInstall)

	// Report results
	successCount := 0
	failureCount := 0
	for _, result := range results {
		if result.Success {
			successCount++
		} else {
			failureCount++
		}
	}

	if failureCount > 0 {
		log.FinishPersistentProgress(fmt.Sprintf("Optional tools installed (%d succeeded, %d failed)", successCount, failureCount))
	} else {
		log.FinishPersistentProgress(fmt.Sprintf("All %d optional tools installed successfully", successCount))
	}

	return nil
}

//nolint:gochecknoinits // Cobra requires an init function to set up the command structure.
func init() {
	rootCmd.AddCommand(installCmd)

	installCmd.Flags().BoolVar(&workEnvironment, "work-env", false,
		"Treat this installation as a work environment (affects some dotfiles)")
	installCmd.Flags().StringVar(&workName, "work-name", "sedg",
		"Use the given name as the work's name")
	installCmd.Flags().StringVar(&workEmail, "work-email", "timor.gruber@solaredge.com",
		"Use the given email address as work's email address")
	installCmd.Flags().StringVar(&shellName, "shell", "zsh",
		"Install given shell if required and set it as user's default")
	installCmd.Flags().StringVar(&shellSource, "shell-source", "auto",
		"Where to find the shell binary: 'auto' (try brew, then system), 'brew' (homebrew only), or 'system' (system package manager only)")
	installCmd.Flags().BoolVar(&installBrew, "install-brew", true,
		"Install brew if not already installed")
	installCmd.Flags().StringVar(&brewPathPosition, "brew-path-position", brewPathPositionFirst,
		"Where to put Homebrew on PATH in interactive shells: 'first' (before system paths) or 'last' (after them)")
	installCmd.Flags().StringVar(&gitCloneProtocol, "git-clone-protocol", "https",
		"Use the given git clone protocol (ssh or https) for git operations")
	installCmd.Flags().StringVar(&gitBranch, "git-branch", "",
		"Use the given git branch for dotfiles repository operations (defaults to repository's default branch). "+
			"Useful for testing changes in feature branches or when running in CI/CD pipelines.")
	installCmd.Flags().BoolVar(&installPrerequisites, "install-prerequisites", false,
		"Automatically install missing prerequisites")
	installCmd.Flags().BoolVar(&installTools, "install-tools", false,
		"Automatically install all optional tools")
	installCmd.Flags().BoolVar(&prepareOnly, "prepare-only", false,
		"Stop before applying dotfiles: install chezmoi and write its config, then exit. "+
			"Optional tools are installed only when --install-tools is also set")

	viper.BindPFlag("work-env", installCmd.Flags().Lookup("work-env"))
	viper.BindPFlag("work-name", installCmd.Flags().Lookup("work-name"))
	viper.BindPFlag("work-email", installCmd.Flags().Lookup("work-email"))
	viper.BindPFlag("shell", installCmd.Flags().Lookup("shell"))
	viper.BindPFlag("shell-source", installCmd.Flags().Lookup("shell-source"))
	viper.BindPFlag("install-brew", installCmd.Flags().Lookup("install-brew"))
	cobra.CheckErr(viper.BindPFlag("brew-path-position", installCmd.Flags().Lookup("brew-path-position")))
	viper.BindPFlag("git-clone-protocol", installCmd.Flags().Lookup("git-clone-protocol"))
	viper.BindPFlag("git-branch", installCmd.Flags().Lookup("git-branch"))

	viper.BindPFlag("install-prerequisites", installCmd.Flags().Lookup("install-prerequisites"))
	viper.BindPFlag("install-tools", installCmd.Flags().Lookup("install-tools"))
	cobra.CheckErr(viper.BindPFlag("prepare-only", installCmd.Flags().Lookup("prepare-only")))
}
