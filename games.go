package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io/ioutil"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Game in a steam library. May or may not be installed.
type Game struct {
	// Official appID or custom shortcut ID
	ID string
	// Warning, may contain Unicode characters.
	Name string
	// Tags, including user-created category and Steam's "Favorite" tag.
	Tags []string
	// Image format (.jpg, .jpeg, or .png).
	ImageExt string
	// Raw bytes of the encoded image (jpg or png) without overlays.
	CleanImageBytes []byte
	// Raw bytes of the encoded image (jpg or png) with overlays.
	OverlayImageBytes []byte
	// Description of where the image was found (backup, official, search).
	ImageSource string
	// Is custom shortcut?
	Custom bool
	// LegacyID used in BigPicture
	LegacyID uint64
}

// Pattern of game declarations in the public profile. It's actually JSON
// inside Javascript, but this way is easier to extract.
const profileGamePattern = `<appID>(\d+)<\/appID>\s*<name><!\[CDATA\[(.+?)\]\]><\/name>`

// Fetches the list of games from the public user profile. This is better than
// looking locally because the profiles give the full game name, which can be
// used for image searches later on.
func addGamesFromProfile(user User, games map[string]*Game) (err error) {
	profile, err := GetProfile(user)
	if err != nil {
		return
	}

	// Fetch game list from public profile.
	pattern := regexp.MustCompile(profileGamePattern)
	for _, groups := range pattern.FindAllStringSubmatch(profile, -1) {
		gameID := groups[1]
		gameName := groups[2]
		tags := []string{""}
		games[gameID] = &Game{gameID, gameName, tags, "", nil, nil, "", false, 0}
	}

	return
}

// addGamesFromLocal reads the app IDs from the local Steam configuration.
// The old public profile XML endpoint was removed by Valve, so this is now the
// main source of games. It includes installed games and games that have been
// played/configured before, even if they are no longer installed.
func addGamesFromLocal(user User, games map[string]*Game) {
	configFile := filepath.Join(user.Dir, "config", "localconfig.vdf")
	configBytes, err := ioutil.ReadFile(configFile)
	if err != nil {
		return
	}
	config := string(configBytes)

	// Find the "apps" block. It has one entry per app known by the local
	// client, with playtime and cloud settings.
	appsKey := regexp.MustCompile(`(?m)^\s*"apps"\s*$`).FindStringIndex(config)
	if appsKey == nil {
		return
	}
	open := strings.Index(config[appsKey[1]:], "{")
	if open < 0 {
		return
	}
	start := appsKey[1] + open
	depth := 0
	end := -1
	for i := start; i < len(config); i++ {
		switch config[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				end = i
				break
			}
		}
	}
	if end < 0 {
		return
	}
	appsBlock := config[start : end+1]

	// Top-level keys in the block are app IDs.
	appIDPattern := regexp.MustCompile(`(?m)^\s*"(\d+)"\s*$`)
	for _, match := range appIDPattern.FindAllStringSubmatch(appsBlock, -1) {
		gameID := match[1]
		if _, exists := games[gameID]; !exists {
			games[gameID] = &Game{gameID, "", []string{}, "", nil, nil, "", false, 0}
		}
	}
}

// addGamesFromSteamAPI uses the official Steam Web API to fetch every game
// owned by the user, including games that were never installed or played.
// It requires a free API key: https://steamcommunity.com/dev/apikey
func addGamesFromSteamAPI(user User, games map[string]*Game, apiKey string) error {
	requestURL := fmt.Sprintf(
		"https://api.steampowered.com/IPlayerService/GetOwnedGames/v1/?key=%v&steamid=%v&include_played_free_games=true&include_appinfo=true&format=json",
		url.QueryEscape(apiKey), url.QueryEscape(user.SteamID64))
	response, err := http.Get(requestURL)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode >= 400 {
		return fmt.Errorf("Steam Web API returned %v", response.Status)
	}
	body, err := ioutil.ReadAll(response.Body)
	if err != nil {
		return err
	}

	var parsed struct {
		Response struct {
			GameCount int `json:"game_count"`
			Games     []struct {
				AppID int    `json:"appid"`
				Name  string `json:"name"`
			} `json:"games"`
		} `json:"response"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return err
	}
	if parsed.Response.GameCount == 0 || len(parsed.Response.Games) == 0 {
		return errors.New("Steam Web API returned an empty game list (check the API key and profile privacy)")
	}

	for _, game := range parsed.Response.Games {
		gameID := strconv.Itoa(game.AppID)
		existing, exists := games[gameID]
		if exists {
			if existing.Name == "" {
				existing.Name = game.Name
			}
			continue
		}
		games[gameID] = &Game{gameID, game.Name, []string{}, "", nil, nil, "", false, 0}
	}
	return nil
}

// addNamesFromStore fills in missing game names using Steam's public store
// metadata endpoint. It needs no API key and is used when the game list came
// only from localconfig.vdf.
func addNamesFromStore(games map[string]*Game) {
	const batchSize = 50

	ids := make([]string, 0, len(games))
	for id, game := range games {
		if game.Name == "" && !game.Custom {
			ids = append(ids, id)
		}
	}

	type storeItemID struct {
		AppID int `json:"appid"`
	}

	for start := 0; start < len(ids); start += batchSize {
		end := start + batchSize
		if end > len(ids) {
			end = len(ids)
		}

		requestIDs := make([]storeItemID, 0, end-start)
		for _, id := range ids[start:end] {
			appID, err := strconv.Atoi(id)
			if err != nil {
				continue
			}
			requestIDs = append(requestIDs, storeItemID{AppID: appID})
		}
		if len(requestIDs) == 0 {
			continue
		}

		input := map[string]interface{}{
			"ids": requestIDs,
			"context": map[string]interface{}{
				"language":     "english",
				"country_code": "US",
				"steam_realm":  1,
			},
			"data_request": map[string]interface{}{
				"include_basic_info": false,
				"include_assets":     false,
			},
		}
		inputBytes, err := json.Marshal(input)
		if err != nil {
			continue
		}

		requestURL := "https://api.steampowered.com/IStoreBrowseService/GetItems/v1/?input_json=" + url.QueryEscape(string(inputBytes))
		response, err := http.Get(requestURL)
		if err != nil {
			continue
		}
		body, err := ioutil.ReadAll(response.Body)
		response.Body.Close()
		if err != nil {
			continue
		}

		var parsed struct {
			Response struct {
				StoreItems []struct {
					ID      int    `json:"id"`
					AppID   int    `json:"appid"`
					Name    string `json:"name"`
					Success int    `json:"success"`
				} `json:"store_items"`
			} `json:"response"`
		}
		if json.Unmarshal(body, &parsed) != nil {
			continue
		}

		for _, item := range parsed.Response.StoreItems {
			if item.Success == 0 || item.Name == "" {
				continue
			}
			id := item.AppID
			if id == 0 {
				id = item.ID
			}
			gameID := strconv.Itoa(id)
			if game, exists := games[gameID]; exists && game.Name == "" {
				game.Name = item.Name
			}
		}
	}
}

// Loads the categories list. This finds the categories for the games loaded
// from the profile and sometimes find new games, although without names.
func addUnknownGames(user User, games map[string]*Game) {
	// Fetch game categories from local file.
	sharedConfFile := filepath.Join(user.Dir, "7", "remote", "sharedconfig.vdf")
	if _, err := os.Stat(sharedConfFile); err != nil {
		// No categories file found, skipping this part.
		return
	}
	sharedConfBytes, err := ioutil.ReadFile(sharedConfFile)
	if err != nil {
		return
	}

	sharedConf := string(sharedConfBytes)
	// VDF pattern: "steamid" { "tags { "0" "category" } }
	gamePattern := regexp.MustCompile(`"([0-9]+)"\s*{[^}]+?"tags"\s*{([^}]+?)}`)
	tagsPattern := regexp.MustCompile(`"[0-9]+"\s*"(.+?)"`)
	for _, gameGroups := range gamePattern.FindAllStringSubmatch(sharedConf, -1) {
		gameID := gameGroups[1]
		tagsText := gameGroups[2]

		for _, tagGroups := range tagsPattern.FindAllStringSubmatch(tagsText, -1) {
			tag := tagGroups[1]

			game, ok := games[gameID]
			if ok {
				game.Tags = append(game.Tags, tag)
			} else {
				// If for some reason it wasn't included in the profile, create a new
				// entry for it now. Unfortunately we don't have a name.
				gameName := ""
				games[gameID] = &Game{gameID, gameName, []string{tag}, "", nil, nil, "", false, 0}
			}
		}
	}
}

// Adds non-Steam games that have been registered locally.
// This information is in the file config/shortcuts.vdf, in binary format.
// It contains the non-Steam games with names, target (exe location) and
// tags/categories. To create a grid image we must compute the Steam ID, which
// is just crc32(target + label) + "02000000", using IEEE standard polynomials.
func addNonSteamGames(user User, games map[string]*Game) {
	shortcutsVdf := filepath.Join(user.Dir, "config", "shortcuts.vdf")
	if _, err := os.Stat(shortcutsVdf); err != nil {
		return
	}
	shortcutBytes, err := ioutil.ReadFile(shortcutsVdf)
	if err != nil {
		return
	}

	// The actual binary format is known, but using regexes is way easier than
	// parsing the entire file. If I run into any problems I'll replace this.
	gamePattern := regexp.MustCompile("(?i)\x00\x02appid\x00(.{1,4})\x01appname\x00([^\x08]+?)\x00\x01exe\x00([^\x08]+?)\x00\x01.+?\x00tags\x00(?:\x01([^\x08]+?)|)\x08\x08")
	tagsPattern := regexp.MustCompile("\\d\x00([^\x00\x01\x08]+?)\x00")
	for _, gameGroups := range gamePattern.FindAllSubmatch(shortcutBytes, -1) {
		gameID := fmt.Sprint(binary.LittleEndian.Uint32(gameGroups[1]))
		gameName := gameGroups[2]

		// BigPicture is still using these
		target := gameGroups[3]
		uniqueName := bytes.Join([][]byte{target, gameName}, []byte(""))
		LegacyID := uint64(crc32.ChecksumIEEE(uniqueName)) | 0x80000000

		game := Game{gameID, string(gameName), []string{}, "", nil, nil, "", true, LegacyID}
		games[gameID] = &game

		tagsText := gameGroups[4]
		for _, tagGroups := range tagsPattern.FindAllSubmatch(tagsText, -1) {
			tag := tagGroups[1]
			game.Tags = append(game.Tags, string(tag))
		}
	}
}

// GetGames returns all games from a given user. It prefers the official Steam
// Web API when an API key is given (which includes never-played games), and
// otherwise reads the local Steam configuration. Local files are also used to
// gather categories and non-Steam shortcuts.
func GetGames(user User, nonSteamOnly bool, appIDs string, apiKey string) map[string]*Game {
	games := make(map[string]*Game, 0)

	if appIDs != "" {
		for _, appID := range strings.Split(appIDs, ",") {
			games[appID] = &Game{appID, "", []string{}, "", nil, nil, "", false, 0}
		}
		return games
	}

	if !nonSteamOnly {
		loadedFromAPI := false
		if apiKey != "" {
			if err := addGamesFromSteamAPI(user, games, apiKey); err == nil {
				loadedFromAPI = true
			} else {
				fmt.Println(err.Error())
			}
		}
		if !loadedFromAPI {
			addGamesFromLocal(user, games)
		}
		addUnknownGames(user, games)
	}
	addNonSteamGames(user, games)

	// Names from localconfig.vdf are missing; fetch them from the public store
	// metadata (no API key needed) so image searches work.
	if apiKey == "" {
		addNamesFromStore(games)
	}

	return games
}
