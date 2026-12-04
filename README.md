# About this fork #

The original project stopped working around 2025: Valve removed the public
`steamcommunity.com/profiles/<id>/games?xml=1` endpoint, so the program could
not detect any Steam games anymore. This fork fixes game detection while
keeping all the original behavior and flags:

- **Local detection**: reads app IDs from `Steam/userdata/<id>/config/localconfig.vdf`
  (every app used on that machine, including free games, tools and non-owned family-shared
  apps that were launched there).
- **Full library**: new optional `-apikey <steam web api key>` flag fetches the
  complete owned library (including never-installed games) from
  `IPlayerService/GetOwnedGames`, and merges it with the local list. Get a key at
  https://steamcommunity.com/dev/apikey.
- **Game names** are resolved through the official `IStoreBrowseService/GetItems`
  endpoint (no API key needed) instead of scraping SteamDB.
- **Clearer `--onlymissingartwork`**: games whose official art already exists on
  Steam are now reported as `already exists on Steam, skipping` instead of
  `not found`, and are excluded from the final could-not-find summary. The
  fallback CDN URL was also fixed (it was missing the `https://` scheme and
  never worked).
- New `-dryrun` flag prints the detected game list and exits without downloading
  anything.

Downloads for all platforms are on the [releases page](https://github.com/DvDlVs/steamgrid/releases/latest).

> **Note:** the fixes in this fork were written with the help of AI (OpenCode), under the direction of the fork owner.

# What is it? #

**SteamGrid** is a standalone, fire-and-forget program to enhance Steam's grid view and Big Picture. It preloads the banner images for all your games (even non-Steam ones) and applies overlays depending on your categories.

You run it once, and it'll set up everything above, automatically, keeping your existing custom images. You can run
again when you get more games or want to update the category overlays.

# Download #

[**steamgrid-windows.zip**](https://github.com/DvDlVs/steamgrid/releases/latest/download/steamgrid_windows.zip)

[**steamgrid-linux.zip**](https://github.com/DvDlVs/steamgrid/releases/latest/download/steamgrid_linux.zip)

[**steamgrid-mac.zip**](https://github.com/DvDlVs/steamgrid/releases/latest/download/steamgrid_mac.zip) (includes Apple Silicon and Intel builds)

# How to use #

1. Download the [latest version](https://github.com/boppreh/steamgrid/releases/latest) and extract the zip wherever.
2. *(optional)* Name the overlays after your categories. So if you have a category “Games I Love”, put a nice little heart overlay there named `games i love.banner.png`. You can rename the defaults that came with the zip or get new ones at [/r/steamgrid](http://www.reddit.com/r/steamgrid/wiki/overlays).
    * Add the extension `.banner` before the image extension for banner art: `games i love.banner.png`
    * Add the extension `.cover` before the image extension for cover art: `games i love.cover.png`
    * Add the extension `.hero` before the image extension for hero art `games i love.hero.png`
    * Add the extension `.logo` before the image extension for logo art `games i love.logo.png`
3. *(optional)* Download a pack of custom images and place it in the `games/` folder. The image files can be either the name of the game (e.g. `Psychonauts.banner.png`) or the game id (e.g. `3830.png`).
    * Add the extension `.banner` before the image extension for banner art: `Psychonauts.banner.png`, `3830.png`
    * Add the extension `.cover`/`p` before the image extension for cover art: `Psychonauts.cover.png`, `3830p.png`
    * Add the extension `.hero`/`_hero` before the image extension for hero art `Psychonauts.hero.png`, `3830_hero.png`
    * Add the extension `.logo`/`_hero` before the image extension for logo art `Psychonauts.logo.png`, `3830_logo.png`
4. *(optional)* Generate a some API Keys to enhance the automatic search:
    * [SteamGridDB API Key](https://www.steamgriddb.com/profile/preferences)
    * [IGDB API Client/Secret](https://api-docs.igdb.com/#about)
5. Run `steamgrid` and wait. No, really, it's all automatic. Not a single key press required.
    * *(optional)* Append `--steamgriddb <api key>` if you've generated one before.
    * *(optional)* Append `--igdbclient <igdb client>` if you've genereated one before.
    * *(optional)* Append `--igdbsecret <igdb secret>` if you've genereated one before.
    * *(optional)* Append `--types <preference>` to choose your preferences between animated steam covers or static ones Available choices : `animated`,`static`. Default : `static`. You can use `animated,static` to download both while preferring animated covers, and `static,animated` for preferring static covers.
    * *(optional)* Append `--styles <preference>` to choose your preferences between the different covers styles from steamgriddb. Available choices : `material`,`white_logo`,`alternate`,`blurred`,`no_logo`. Default: `alternate`. You can also input multiple comma-separated choices in the same manners of the `--types` argument.
    * *(optional)* Append `--appids <appid1,appid2>` to only process the specified appID(s)
    * *(optional)* Append `-apikey <steam web api key>` to detect the full owned library (including never-installed games) from the Steam Web API, merged with the local config. Get a key at https://steamcommunity.com/dev/apikey.
    * *(optional)* Append `-dryrun` to only print the detected games, without downloading anything.
    * *(optional)* Append `--onlymissingartwork` to only download artworks missing on the official servers.
    * *(optional)* Append `-nonsteamonly` to only search artworks for non-steam games added onto the Steam client.
    * *(optional)* Append `-skip<preference>` to skip searching and downloading parts from certain artwork elements. Available choices : `-skipbanner`,`-skipcover`,`-skiphero`,`-skiplogo`. For example: Appending `-skiplogo -skipbanner` will prevent steamgrid to search and download logo and banners for any games.
    * *(optional)* Append `-skipsteam` to not download the default artworks from Steam.
    * *(optional)* Append `-skipgoogle` to skip search and downloads from Google.
    * *(tip)* Run with `--help` to see all available options again.
6. Read the report and open Steam in grid view to check the results.

---

[![Results](https://i.imgur.com/HiBCe7p.png)](https://i.imgur.com/HiBCe7p.png)
[![Grid view screenshot](http://i.imgur.com/abnqZ6C.png)](http://i.imgur.com/abnqZ6C.png)
[![Big Picture screenshot](http://i.imgur.com/gv7xDda.png)](http://i.imgur.com/gv7xDda.png)

# Features #

- Grid images are used both in the grid view and Big Picture mode, and SteamGrid works on both.
- Automatically detects Steam installation even in foreign language systems. If
  it still doesn't work for you, just drag and drop the Steam installation folder
  onto the executable for a manual override.
- Detects all local Steam users and customizes their grid images individually.
- Downloads images from two different servers, and falls back to a Google
  search as last resort (don't worry, it'll tell you if that happens).
- If a game is missing a name (common for prototypes and unlaunched games), it
  gets the name from the official Steam store API.
- Loads your categories from the local Steam installation.
- Applies transparent overlays based on each game categories (make sure the name
  of the overlay file is the name of the category).
- If you already have any customized images, it'll use them and apply the
  overlay, but keeping a backup.
- If you have images in the directory `games/`, it'll search by game name or by id and use them.
- Works just as well with non-Steam games.
- Supports PNG and JPG images.
- Supports games with multiple categories.
- No installation required, just extract the zip and double click.
- Works with Windows, Linux, and macOS, 32 or 64 bit.
- 100% fire and forget, no interaction required, and can cancel and retry at any moment.

# Something wrong? #

- **Why are there crowns and other icons on top of my images?**: Those are the default overlays for categories, found in the folder `overlays by category/`. You can download new ones, or just delete the file and re-run SteamGrid to remove the overlay.
- **Fails to find steam location**: You can drag and drop the Steam installation folder (not the library!) into `steamgrid.exe` for a manual override.
- **A few images were not found**: Some images are hard to find. The program may miss a game, especially betas, prototypes and tests, but you can set an image manually through the Steam client (right click > `Set Custom Image`). Run `steamgrid` again to apply the overlays. If you know a good source of images, drop me a message.
- **No overlays found**: make sure you put your overlays inside the `overlays by category` folder, and it's near the program itself. This error means absolutely no overlays were found, without even taking your categories names into consideration.
- **It didn't apply any overlays**: ensure the overlay file name matches your category name, including possible punctuation (differences in caps are ignored). For example, `favorites.png` is used for the `Favorites` category.
- **I'm worried this is a virus**: I work with security, so no offense taken from a little paranoia. The complete source code is provided at this [Github repo](https://github.com/boppreh/steamgrid). If you are worried the binaries don't match the source, you can install Go on your machine and run the sources directly. All it does is save images inside `Steam/userdata/ID/config/grid`. It does connect to the internet, but only to fetch game names from you Steam profile and download images into the Steam's grid image folder. Nothing is installed or saved in the Windows registry, and aside from images downloaded, it should leave the computer exactly as it found.

If you encounter any problems, please [open an issue](https://github.com/boppreh/steamgrid/issues/new). All critics and suggestions are welcome.
