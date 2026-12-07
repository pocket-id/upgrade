package tov3

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"net/url"
	"path"
	"slices"
	"strings"

	"github.com/pocket-id/upgrade/internal/storage"
)

const (
	applicationAssetsPath       = "application-assets"
	legacyApplicationAssetsPath = "application-images"
	legacyInitedPath            = applicationAssetsPath + "/.inited"
	// assetKeyPrefix prefixes the kv rows in which v3 records the file of each application asset, or an empty value for one an administrator deleted
	assetKeyPrefix             = "application_asset_"
	legacyClientImagesPath     = "oidc-client-images"
	clientImagesPath           = "client-images"
	defaultProfilePicturesPath = "profile-pictures/defaults"
)

// The default images earlier versions copied into the storage, by file name
// v3 only restores its current default images where none is stored
var legacyBundledImageHashes = map[string][]string{
	"logoLight.svg":  {"6d42c88cf6668f7e57c4f2a505e71ecc8a1e0a27534632aa6adec87b812d0bb0"},
	"logoDark.svg":   {"0421a8d93714bacf54c78430f1db378fd0d29565f6de59b6a89090d44a82eb16"},
	"background.jpg": {"138d510030ed845d1d74de34658acabff562d306476454369a60ab8ade31933f"},
	"background.webp": {
		"3fc436a66d6b872b01d96a4e75046c46b5c3e2daccd51e98ecdf98fd445599ab",
		"fc9ea4a7d9ac36321d9d5a34e7f0c346f5cb47254e1ee8fb75aac8b58db04230",
	},
}

// upgradeStorage moves the stored files to the layout v3 expects
func upgradeStorage(ctx context.Context, db *sql.DB, files storage.FileStorage) error {
	err := moveApplicationAssets(ctx, files)
	if err != nil {
		return fmt.Errorf("failed to move application assets: %w", err)
	}
	err = cleanApplicationAssets(ctx, db, files)
	if err != nil {
		return fmt.Errorf("failed to clean up application assets: %w", err)
	}
	err = recordApplicationAssets(ctx, db, files)
	if err != nil {
		return fmt.Errorf("failed to record application assets: %w", err)
	}
	err = moveClientImages(ctx, db, files)
	if err != nil {
		return fmt.Errorf("failed to move OIDC client logos: %w", err)
	}

	// v3 keeps the generated default profile pictures in its cache folder, and renders the ones it needs again
	err = files.DeleteAll(ctx, defaultProfilePicturesPath)
	if err != nil {
		return fmt.Errorf("failed to delete the default profile pictures: %w", err)
	}
	return nil
}

// moveApplicationAssets moves the folder of earlier versions to its new name
// Copying everything before deleting the old folder lets an interrupted move finish on the next run
func moveApplicationAssets(ctx context.Context, files storage.FileStorage) error {
	paths, err := files.List(ctx, legacyApplicationAssetsPath)
	if err != nil || len(paths) == 0 {
		return err
	}

	for _, oldPath := range paths {
		newPath := path.Join(applicationAssetsPath, strings.TrimPrefix(oldPath, legacyApplicationAssetsPath+"/"))
		err = copyFile(ctx, files, oldPath, newPath)
		if err != nil {
			return err
		}
	}

	slog.Info("Moved application assets to their new folder", slog.Int("count", len(paths)))
	return files.DeleteAll(ctx, legacyApplicationAssetsPath)
}

// cleanApplicationAssets removes the default images of earlier versions and replaces the marker that said they were copied
func cleanApplicationAssets(ctx context.Context, db *sql.DB, files storage.FileStorage) error {
	paths, err := files.List(ctx, applicationAssetsPath)
	if err != nil {
		return err
	}

	// Delete the default images of earlier versions, so v3 restores its current ones
	inited, hasBackground := false, false
	for _, p := range paths {
		dir, name := path.Split(p)
		switch {
		case p == legacyInitedPath:
			inited = true
			continue
		case dir != applicationAssetsPath+"/":
			continue
		case strings.TrimSuffix(name, path.Ext(name)) == "background":
			hasBackground = true
		}

		hash, err := hashFile(ctx, files, p)
		if err != nil {
			return fmt.Errorf("failed to hash '%s': %w", p, err)
		}
		if !slices.Contains(legacyBundledImageHashes[name], hash) {
			continue
		}
		slog.Info("Removing the default application image of an earlier version", slog.String("name", name))
		err = files.Delete(ctx, p)
		if err != nil {
			return fmt.Errorf("failed to remove '%s': %w", p, err)
		}
	}

	// Earlier versions wrote one marker once the default images were copied, so a missing background meant an administrator deleted it
	// v3 tracks that per image, and would restore the background without an empty row
	if !inited {
		return nil
	}
	if !hasBackground {
		err = recordApplicationAsset(ctx, db, "background", "")
		if err != nil {
			return err
		}
	}
	return files.Delete(ctx, legacyInitedPath)
}

// recordApplicationAssets records the application assets that are left in the kv rows v3 reads them from
// v3 only copies its default images for assets without a row, and treats them as not set otherwise
func recordApplicationAssets(ctx context.Context, db *sql.DB, files storage.FileStorage) error {
	paths, err := files.List(ctx, applicationAssetsPath)
	if err != nil {
		return err
	}

	for _, p := range paths {
		dir, fileName := path.Split(p)
		if dir != applicationAssetsPath+"/" {
			continue
		}
		err = recordApplicationAsset(ctx, db, strings.TrimSuffix(fileName, path.Ext(fileName)), fileName)
		if err != nil {
			return err
		}
	}
	return nil
}

// recordApplicationAsset keeps an existing row, so a repeated run leaves the result of an earlier one alone
func recordApplicationAsset(ctx context.Context, db *sql.DB, name string, fileName string) error {
	_, err := db.ExecContext(ctx, `INSERT INTO kv ("key", value) VALUES ($1, $2) ON CONFLICT ("key") DO NOTHING`, assetKeyPrefix+name, fileName)
	if err != nil {
		return fmt.Errorf("failed to record the application asset '%s': %w", name, err)
	}
	return nil
}

// moveClientImages moves client logos, which earlier versions stored under the raw client ID in another folder, to their hashed path
// Each logo is copied before it is deleted, so an interrupted move finishes on the next run
func moveClientImages(ctx context.Context, db *sql.DB, files storage.FileStorage) error {
	paths, err := files.List(ctx, legacyClientImagesPath)
	if err != nil || len(paths) == 0 {
		return err
	}

	rows, err := db.QueryContext(ctx, `SELECT id, image_type, dark_image_type FROM clients WHERE image_type IS NOT NULL OR dark_image_type IS NOT NULL`)
	if err != nil {
		return err
	}
	defer rows.Close()

	// Collect the moves before touching the storage, which may live in this database and need the connection the open query holds
	moves := map[string]string{}
	for rows.Next() {
		var (
			clientID      string
			imageType     sql.NullString
			darkImageType sql.NullString
		)
		err = rows.Scan(&clientID, &imageType, &darkImageType)
		if err != nil {
			return err
		}

		// Earlier versions only allowed client IDs that are safe as file names, except for CIMD clients whose URL was hashed
		legacyID := clientID
		u, err := url.Parse(clientID)
		if err == nil && strings.EqualFold(u.Scheme, "https") && u.Hostname() != "" {
			legacyID = "cimd-" + sha256Hex(clientID)
		}

		for suffix, ext := range map[string]sql.NullString{"": imageType, "-dark": darkImageType} {
			oldPath := path.Join(legacyClientImagesPath, legacyID+suffix+"."+ext.String)
			if ext.Valid && slices.Contains(paths, oldPath) {
				moves[oldPath] = path.Join(clientImagesPath, sha256Hex(clientID)+suffix+"."+ext.String)
			}
		}
	}
	err = rows.Close()
	if err != nil {
		return err
	}

	for oldPath, newPath := range moves {
		err = copyFile(ctx, files, oldPath, newPath)
		if err != nil {
			return err
		}
		err = files.Delete(ctx, oldPath)
		if err != nil {
			return err
		}
	}

	if len(moves) > 0 {
		slog.Info("Moved client logos to their hashed paths", slog.Int("count", len(moves)))
	}
	return nil
}

func copyFile(ctx context.Context, files storage.FileStorage, oldPath string, newPath string) error {
	reader, err := files.Open(ctx, oldPath)
	if err != nil {
		return err
	}
	defer reader.Close()
	return files.Save(ctx, newPath, reader)
}

func hashFile(ctx context.Context, files storage.FileStorage, filePath string) (string, error) {
	reader, err := files.Open(ctx, filePath)
	if err != nil {
		return "", err
	}
	defer reader.Close()

	h := sha256.New()
	_, err = io.Copy(h, reader)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func sha256Hex(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}
