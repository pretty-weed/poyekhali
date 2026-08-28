package ksp

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/andygrunwald/vdf"
	"github.com/atburke/krpc-go/spacecenter"

	logger "github.com/pretty-weed/poyekhali/log"
	pTypes "github.com/pretty-weed/poyekhali/types"
	"github.com/pretty-weed/poyekhali/util"
)

type KSPSaves map[string]pTypes.KSPSave

type MultipleInstallations struct {
	Paths []string
	Err   error
}

func (e MultipleInstallations) Error() string {
	return fmt.Sprintf("There are multiple KSP installations found: %s", strings.Join(e.Paths, ", "))
}

func GetLibPathsFromVDF(path string) ([]string, error) {
	logger.Log("looking for lib paths in %s", path)
	// Main conf file where Steam registers all library locations
	libPaths := make([]string, 0)
	file, err := os.Open(path)
	if err != nil {
		return libPaths, err
	}
	p := vdf.NewParser(file)
	vdfDat, err := p.Parse()

	if err != nil {
		return libPaths, fmt.Errorf("cannot open Steam library folders config: %w", err)
	}

	defer file.Close()
	logger.Log("vdf dat: %v", vdfDat)
	libraryFolders, ok := vdfDat["libraryfolders"]
	if !ok {
		keys := make([]string, len(vdfDat))
		for k := range vdfDat {
			keys = append(keys, k)
		}
		return libPaths, fmt.Errorf("No library paths specified in vdf file. Found keys: %v", keys)
	}
	castFolders, ok := libraryFolders.(map[string]interface{})
	if !ok {
		return libPaths, fmt.Errorf("Failed first cast of libraryFolders[%T] (%v)", libraryFolders, libraryFolders)
	}
	for k, fd := range castFolders {
		folderDat, ok := fd.(map[string]interface{})

		logger.Log("getting paths: %v=%v", k, folderDat)
		fp, ok := folderDat["path"]
		if ok {
			logger.Log("got fp [%T]: %v", fp, fp)
			filePath, ok := fp.(string)
			if !ok {
				logger.Log("Error converting %v to string", fp)
				return libPaths, fmt.Errorf("Encountered error converting %v to a string", fp)
			}
			libPaths = append(libPaths, filePath)
		} else {
			util.FlushAndPanic(errors.New("no paths key"))
		}
	}
	return libPaths, nil
}

// Launchable vehicles, save, error
func GetLaunchableFromRoot(kspRoot string, sc *spacecenter.SpaceCenter) ([]pTypes.LaunchableVessel, string, error) {
	// ToDo: maybe wrap errors
	launchVehicles := []pTypes.LaunchableVessel{}

	saves, err := GetKSPSaves(kspRoot)
	if len(saves) < 1 {
		return launchVehicles, "", NoSavesError()
	} else if len(saves) > 1 {
		return launchVehicles, "", ManySavesError(saves)
	}
	if err != nil {
		return launchVehicles, "", err
	}
	var save pTypes.KSPSave
	for _, v := range saves {
		save = v
	}
	launchVehicles, err = save.GetLaunchableVessels(sc)
	if err != nil {
		return launchVehicles, "", err
	}
	return launchVehicles, save.Name(), nil

}

func FindKSPRoot() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}
	vdfPath := filepath.Join(home, ".steam/steam/steamapps/libraryfolders.vdf")

	// Always check the default base path first
	libraryPaths := []string{filepath.Join(home, ".steam/steam")}
	additionalLibPaths, err := GetLibPathsFromVDF(vdfPath)
	if err != nil {
		util.FlushAndPanic(err)
		// return "", err
	}
	libraryPaths = append(libraryPaths, additionalLibPaths...)

	roots := []string{}

	for _, lib := range libraryPaths {
		kspPath := filepath.Join(lib, "steamapps/common/Kerbal Space Program")
		if _, err := os.Stat(kspPath); err == nil {
			roots = append(roots, kspPath)
		}
	}
	if len(roots) < 1 {
		return "", fmt.Errorf("Kerbal Space Program installation not found in Steam libraries")

	} else if len(roots) > 1 {
		for ri, root := range roots {
			if ri == 0 {
				continue
			}
			sameFile, err := util.IsSameFile(root, roots[0])
			if err != nil {
				wrappedErr := fmt.Errorf("critical failure: %w", err)
				logger.Log("Error getting file sameness: %v", wrappedErr)
				continue
			}
			if !sameFile {
				return "", fmt.Errorf("%s and %s are not the same file", root, roots[0])
			}
		}
	}
	return roots[0], nil
}

func saveDirContextCheck(path string) error {
	base := filepath.Base(filepath.Dir(path))
	if base == "scenarios" || base == "training" {
		return filepath.SkipDir
	}
	return nil
}

func GetKSPSaves(kspRoot string) (KSPSaves, error) {
	var err error
	saves := make(KSPSaves)
	if kspRoot == "" {
		kspRoot, err = FindKSPRoot()
		if err != nil {
			logger.Log("")
			return saves, err
		}
	}

	savesPath := filepath.Join(kspRoot, "saves")
	err = filepath.WalkDir(savesPath, func(path string, d fs.DirEntry, err error) error {
		if err := saveDirContextCheck(path); err != nil {
			return err
		}
		return nil
	})
	entries, err := os.ReadDir(savesPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read saves directory: %w", err)
	}

	for _, entry := range entries {
		if !entry.IsDir() || entry.Name() == "training" || entry.Name() == "scenarios" {
			continue
		}

		saveName := entry.Name()
		shipsPath := filepath.Join(savesPath, saveName, "Ships")

		if _, err := os.Stat(shipsPath); err == nil {
			currentSave := pTypes.NewSave(saveName)
			craftDirs, _ := os.ReadDir(shipsPath)
			for _, craftDir := range craftDirs {
				if craftDir.IsDir() {
					currentSave.CraftDirectories = append(currentSave.CraftDirectories, craftDir.Name())
				}
			}
			saves[currentSave.Name()] = *currentSave
		}
	}
	return saves, nil
}

func GetKSPSave(kspRoot string, saveName string) (pTypes.KSPSave, error) {
	saves, err := GetKSPSaves(kspRoot)
	if err != nil {
		return pTypes.KSPSave{}, err
	}
	save, ok := saves[saveName]
	if !ok {
		return save, InvalidSaveError(saveName)
	}
	return save, nil
}

type ManySaves struct {
	Count int
	saves KSPSaves
}

func ManySavesError(saves KSPSaves) *ManySaves {
	return &ManySaves{len(saves), saves}
}

func (e *ManySaves) Error() string {
	return fmt.Sprintf("Too many Saves found: %d (%v)", e.Count, e.saves)
}

type NoSaves struct{}

func NoSavesError() *NoSaves {
	return &NoSaves{}
}

func (e *NoSaves) Error() string {
	return "No saves found"
}

type NoSelectedSave struct{}

func NoSelectedSaveError() *NoSelectedSave {
	return &NoSelectedSave{}
}

func (e *NoSelectedSave) Error() string {
	return "No Save Currently Selected"
}

// ToDo: Add root dir maybe
type InvalidSave struct {
	saveName string
}

func InvalidSaveError(saveName string) *InvalidSave {
	return &InvalidSave{saveName}
}

func (e *InvalidSave) Error() string {
	return fmt.Sprintf("the save %s was not found", e.saveName)
}

func AsError[E error](e error) bool {
	var tErr E
	return errors.As(e, &tErr)

}

func IsNoSavesError(e error) bool {
	return AsError[*NoSaves](e)
}

func IsManySavesError(e error) bool {
	return AsError[*ManySaves](e)
}

func IsInvalidSaveError(e error) bool {
	return AsError[*InvalidSave](e)
}

func IsNoSaveSelectedError(e error) bool {
	return AsError[*NoSelectedSave](e)
}
