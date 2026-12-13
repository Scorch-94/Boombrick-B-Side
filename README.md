# Boombrick B-Side

> [!NOTE]
> **This is a vibecoded fork.** Boombrick B-Side is [Boombrick](https://github.com/ujjwal313/boombrick) by [ujjwal313](https://github.com/ujjwal313), changed to suit one person's taste. The changes were written by an AI coding assistant (Claude) from plain-language requests, and tried out on a TrimUI Brick. Expect rough edges, and please report problems with anything listed under [What B-Side adds](#what-b-side-adds) or [Smaller changes](#smaller-changes) [here](https://github.com/Scorch-94/Boombrick-B-Side/issues), not to the original project. Everything else is the original's work: if you like the player, the credit is ujjwal313's.

A music player for the [TrimUI Brick](https://trimui.com) running [NextUI](https://github.com/LoveRetro/NextUI). It plays the music on your SD card, streams your Spotify playlists and podcasts, finds covers and synced lyrics, and downloads songs and albums from YouTube Music for offline listening. Its colours come from the album that's playing.

B-Side installs beside the original Boombrick, so you can keep both. It has its own folder, library, settings and log, and updates itself from this fork's releases. Both read the same `Music` folder.

<p align="center">
  <img src=".github/resources/screenshots/overview.png" alt="Boombrick's screens: Now Playing, synced lyrics, the library, YouTube Music, downloads and the queue">
</p>

The screenshots above are of the original Boombrick; those below show what B-Side adds and changes. See [CHANGELOG.md](CHANGELOG.md) for what each B-Side release adds.

## What B-Side adds

- **Podcasts tab:** your Spotify podcasts, in three lists: episodes you're part way through on any device, the shows you follow, and your saved episodes. Episodes play from where you left off, and your place goes back to Spotify as you listen, so your phone picks up from there. Left and Right on Now Playing jump 30 seconds during an episode. [More below](#podcasts).
- **Audiobooks tab:** your `.m4b` and `.m4a` audiobooks from the `Audiobooks` folder on the SD card, each picked up where you left it, even after quitting, with its chapters: L1 and R1 go from chapter to chapter, and Left and Right on Now Playing jump 30 seconds. [More below](#audiobooks).<br><img src=".github/resources/screenshots/b-side/audiobook-chapters.png" width="420" alt="An audiobook on Now Playing, with its chapter">
- **Playback speed:** audiobooks and podcast episodes play from 0.75× to 2×, without the voices going higher or lower, set in the quick menu while one plays. Music always plays as recorded.<br><img src=".github/resources/screenshots/b-side/playback-speed.png" width="420" alt="The quick menu with playback speed set to 1.25×">
- **Bluetooth headphone controls:** play/pause, next and previous from headphones and speakers, AirPods' and Beats' taps included, with the screen on or off and in background play. Boombrick tells them what's playing, for headphones that pause when you take an earbud out. [More below](#bluetooth-headphones).
- **Playlists:** `.m3u`, `.m3u8` and `.csv` files in `Music/Playlists` become playlists in the Library. A `.csv` exported from Spotify by Exportify or TuneMyMusic is matched to your songs by Spotify track, title, artist, album and length, and songs you don't have stream from Spotify in their place. [More below](#playlists).
- **Find a playlist's missing songs on YouTube Music:** Start on a `.csv` playlist's page looks for the songs you don't have on YouTube Music and downloads them, as the Spotify import does. It works with playlists exported from Apple Music (TuneMyMusic's or Soundiiz's "Apple Music to file"), and with Spotify off. [More below](#finding-missing-songs).
- **Make and edit playlists on the Brick:** X adds a song to a playlist, from Now Playing or an album's or playlist's page, or to a new one you name. Select on a playlist's page edits it: move songs, take them out, rename or delete it. [More below](#making-and-editing-playlists).<br><img src=".github/resources/screenshots/b-side/playlist-editing.png" width="420" alt="A playlist being edited, a song being moved">
- **Library management:** Settings → Library lists your duplicate songs and albums, deletes songs and albums from the card, and deletes every download you also have elsewhere in one go. [More below](#library-management).<br><img src=".github/resources/screenshots/b-side/library-management.png" width="420" alt="Settings → Library listing duplicate songs">
- **No duplicate downloads:** YouTube Music marks songs already in your library, from anywhere in your music folder, with "In library", and downloading skips them (X again downloads anyway). Playing one plays your copy.<br><img src=".github/resources/screenshots/b-side/youtube-in-library.png" width="420" alt="YouTube Music results, one marked In library">
- **Library search:** X in the Library searches artists, albums and songs as you type; L2 and R2 show all of them, or only songs, albums or artists.<br><img src=".github/resources/screenshots/b-side/library-search.png" width="420" alt="Library search with All, Songs, Albums and Artists filters">
- **Shuffle all songs:** at the top of the Library's Songs list, and as a card on Home. It plays only the songs on your SD card, never Spotify streams.
- **A Home you arrange:** switch each section on or off and put them in your order, in Settings → Home sections. Besides the original's sections, Home can show:<br><img src=".github/resources/screenshots/b-side/home-sections.png" width="420" alt="Settings → Home sections">
  - **Recently played** and **Most played**: the songs you played last and most, from your SD card and Spotify. A song counts once you've heard half of it, or 30 seconds of a longer one, background play included; A plays the row from that song and Y queues it.
  - **Stats**: music played (time actually listened, background play included), songs played, your listening streak, top artist and top song, and your library's length and its songs, albums, artists, genres and playlists, with audiobooks finished.<br><img src=".github/resources/screenshots/b-side/home-stats.png" width="420" alt="Home's Stats row">
  - **Shuffle**: all your songs, shuffled.
  - **Random albums**: six albums picked afresh each time the app opens, full albums before singles.
  - **Playlists**: your playlist files.
  - **Podcasts**: the shows you follow.
  - **Latest releases**: the newest albums, EPs and singles of the artists you follow on Spotify, from the last six months, each over its artist; A opens one.<br><img src=".github/resources/screenshots/b-side/home-releases.png" width="420" alt="Home's Latest releases row">
  - Spotify **podcast episodes you've started**, and **audiobooks** you're part way through, in Continue listening.
- **Top tabs setting:** hide the tabs you don't use, in Settings → Top tabs. Hiding a tab only hides it: Spotify stays signed in, and Spotify songs in your playlists and on Home still stream. (Settings → Integrations is what switches a service off.)
- **Function buttons:** the Brick's two lit F1 and F2 buttons each do what you pick in Settings: play or pause, next or previous track, back or forward 30 seconds, shuffle, repeat, sleep timer, screen off, add to playlist, Now Playing, go to the album or artist of the song playing, shuffle all songs, playback speed, lyrics, the queue, lock and unlock the buttons, search, the Bluetooth devices list, or reconnect the Bluetooth device used last. In an audiobook, next and previous go by chapter. Pressing both together, tapping either twice, and holding either half a second can each have an action of their own. They're all set in Settings → **Function keys**, with a tab for F1, F2 and F1 + F2 (L1 and R1 go between them), each with its single press, double press and long press. **Lock buttons with the screen off** stops any button doing anything with the screen off, so nothing skips in a pocket; Power turns the screen back on, and headphone buttons still work. Whatever press is set to Lock / unlock still works while locked, so the same press unlocks and locks the buttons with the screen off, and a quiet two-note sound says which: rising to unlock, falling to lock. A lock in the status bar shows when it's on. **D-pad skips with the screen off** has Left and Right go to the previous and next track with the screen off, as L1 and R1 do, unless the buttons are locked.<br><img src=".github/resources/screenshots/b-side/function-keys.png" width="420" alt="Settings → Function keys, choosing F1's single press">
- **Bluetooth devices:** connect and disconnect the headphones, speakers and controllers paired in NextUI from the quick menu, without leaving B-Side; see [Bluetooth headphones](#bluetooth-headphones).<br><img src=".github/resources/screenshots/b-side/bluetooth-devices.png" width="420" alt="The Bluetooth devices list">
- **Save power with the screen off:** a setting that puts the CPU in NextUI's power-save mode while the screen is off. It runs at up to 1.2 GHz rather than 1.8 GHz and speeds up more slowly, and goes back to normal when the screen comes on or you quit. Play, pause and skip may react a little later with the screen off.
- **Plex:** a Plex tab plays the music on your Plex Media Server, at home or away: through your own address (a domain set in Plex's Custom server access URLs) or Plex's Remote Access. Sign in once with a code at plex.tv/link, then browse its albums, recently added, artists and playlists, or search them. Songs are fetched as they play, the next ones ahead, and kept on the card, so they play on offline. [More below](#plex).
- **Sync with PC:** Sync with PC in the quick menu (Menu) syncs the Brick with B-Side for PC over Wi-Fi: play counts, listening time, playlists both ways, audiobook places, and the songs you downloaded on the Brick copied to the PC. [More below](#sync-with-pc).
- **Hotkeys:** Menu + volume sets the screen's brightness; Menu + Start quits.
- **Album view setting:** the Library's albums as a 4 × 2 grid (the default), three across with big covers as in the original, or a list.<br><img src=".github/resources/screenshots/b-side/album-view.png" width="420" alt="The Library's albums in a 4 × 2 grid">
- **Clock setting:** the time at the top left on the 24-hour or the 12-hour clock.

## Smaller changes

Compared with the original Boombrick:

- **The lights follow the battery:** while B-Side is open, the LEDs follow NextUI's rules, as in NextUI itself. They breathe green while charging and go back to your own light settings when you unplug. They also blink orange below 20% and red below 10%. NextUI only does this while one of its own apps is running, so before, the lights could stay green after unplugging.
- **Charging:** a lightning bolt shows on the battery icon in the status bar while the Brick is charging, or full on the charger.<br><img src=".github/resources/screenshots/b-side/charging.png" width="520" alt="The status bar with a lightning bolt on the battery">
- **Times over an hour show hours:** 1:15:12 rather than 75:12, on Now Playing and in lists.
- **Now Playing controls:**
  - Left and Right are previous and next track.
  - A plays or pauses.
  - Up switches shuffle and Down steps repeat; X no longer does anything there.
  - L1 and R1 still skip as well.
- **Long text scrolls:** on Now Playing, a title, artist or album too long to fit scrolls to show the rest, rather than ending in "…"; in lists and on cards, the selected item's does, half a second after it's selected.
- **Now Playing looks:** play/pause is no longer highlighted all the time; each control flashes when its button is pressed. The Lyrics button under the controls is gone: Y Lyrics shows in the hint bar instead.
- **Spotify search works like the Library's:** everything found shows beside the keyboard as you type, under All, Songs, Albums and Artists with their counts. L2 and R2 go round them, wrapping at the ends. A plays a song or opens an album or artist; Y queues a song; X imports a song or an album. There's no separate results screen.<br><img src=".github/resources/screenshots/b-side/spotify-search.png" width="420" alt="Spotify search with All, Songs, Albums and Artists beside the keyboard">
- **Album, genre and playlist pages:** they have no Play or Shuffle buttons, in the Library and on Spotify (playlists, Liked Songs, Latest releases and albums found by a search). They open on the first track; A plays from the track you're on and Y queues it.<br><img src=".github/resources/screenshots/b-side/album-page.png" width="420" alt="An album's page, opening on its first track">
- **Choosing something to play opens Now Playing:** a song, album, playlist, episode or station. B goes back to where you were.
- **Library albums:** a 4 × 2 grid with smaller covers, rather than three across. The original's view is a setting.
- **Random albums on Home:** each card shows the album's title and artist.
- **NextUI only:** B-Side isn't built for CrossMix or Knulli.
- **Its own name and folders:** `Boombrick B-Side`, so that it never replaces the original and the original's updates never replace it.

## Installing

You need a TrimUI Brick or Brick Pro with NextUI. Wi-Fi is used for Spotify, YouTube Music, covers, lyrics, fonts and updates; music on the card plays without it. Spotify needs a Premium account.

1. Download `Boombrick-B-Side.pak.zip` from the [latest release](https://github.com/Scorch-94/Boombrick-B-Side/releases/latest). (`Boombrick-B-Side-PakStore.zip` is the same app for the Pak Store, which unzips it into the app's folder; it isn't for the root of the card.)
2. Unzip it at the root of the SD card. It goes to `Tools/tg5040/Boombrick B-Side.pak`; your other apps, the original Boombrick included, stay as they are.
3. Put your music in the card's `Music` folder, making it if it isn't there. Any layout of folders inside it works; `Artist/Album/01 Title.flac` works best when files have no tags. The empty library shows the folder B-Side reads, and Y there scans it again.
4. Start **Boombrick B-Side** from Tools. The library is scanned on the first launch, and again on every launch after that.

### Updating

Open Settings from the quick menu (Menu). When a newer release is out, the app's card offers **Update Boombrick**. The update downloads, is checked, and is installed the next time B-Side starts; choose **Quit now** and open it again.

Versions 0.7.0 to 0.7.2 checked the original Boombrick's releases by mistake, so their Update button stalls: install 0.7.3 or later from its zip once, and updates work from Settings after that.

The Downloader card updates yt-dlp, which YouTube Music downloads use, the same way.

## Features

All of the original Boombrick's features are here:

- **Your music:** MP3, FLAC, Opus and M4A (AAC), gapless, with ReplayGain levelling. Browse by album, artist, song, playlist or genre; the queue has shuffle and repeat and is kept between launches.
- **Covers** from the files, folder pictures or the Cover Art Archive.
- **Synced lyrics** from the files, `.lrc` files or LRCLIB, with the line being sung highlighted.
- **Every script:** titles and lyrics in Japanese, Chinese, Korean, Arabic, Hebrew, Thai, Hindi and the other main Indian scripts, and emoji. Each script's font is downloaded over Wi-Fi the first time it's needed, then kept on the card.
- **YouTube Music:** search, browse albums and artists, and download songs as tagged Opus files with covers and lyrics. A song that is still downloading plays as soon as it lands.
- **Spotify** (Premium): sign in with a code on your phone, then play Liked Songs and your playlists, Spotify's own mixes included, in the same queue as your music. Streams play at 96, 160 or 320 kbps over Wi-Fi.
- **Spotify import:** download your playlists' songs, or Liked Songs, from YouTube Music to keep them offline. Each song is matched by its ISRC, or its title, artist and length, and you check the doubtful ones. A Spotify song with a downloaded copy plays the copy, without Wi-Fi.
- **Internet radio** from Radio Browser, with stations you save on Home.
- **Sleep timer:** 15 to 60 minutes, or the end of the track or album, with a fade.
- **Play in background** from the quick menu: the music goes on after you leave B-Side, as while you play a game, with the volume keys as usual. Open B-Side again to take it back.
- **Screen off** with Power, with the music still playing and the buttons for skipping and pausing still working.
- **Updates** for B-Side and its downloader, from Settings.

## Podcasts

With Spotify signed in, the **Podcasts** tab lists the podcasts on your Spotify account: **Continue** (episodes you are part way through, on any device), **Shows** (the podcasts you follow) and **Your Episodes** (the ones you saved). L2 and R2 change between them. A show lists its newest 200 episodes. A plays an episode from where you left off; Y adds it to the queue. Your place goes back to Spotify every 30 seconds while an episode plays, when you pause and when you move on, so the Spotify app on your phone carries on from there. On Now Playing, Left and Right jump 30 seconds back and forward during an episode.

Only episodes Spotify hosts itself play; the ones it only links to, on the podcast's own host, show "Not playable yet".

## Audiobooks

The **Audiobooks** tab, to the right of Podcasts, lists the books in the `Audiobooks` folder at the top of the SD card, beside `Music`. A book is either a single file (an `.m4b`, or an `.m4a`, `.mp3`, `.flac` or `.opus`) or a folder of them, one book per folder, played in the order of their track tags, then their file names. The title and author come from the tags (album, then title; album artist, then artist), or the file or folder name. Books aren't added to the music library.

Books you're part way through come first, the one you last listened to at the top, with how much is left and how far through you are; then the ones you haven't started, then the finished ones. A plays a book from where you left it, a few seconds back so you hear where you were; X starts it over from the beginning; Select lists its chapters; Y looks for new books. Your place is kept every 15 seconds while a book plays, and at once when you pause, move to another chapter file, play something else or quit, background play included. On Now Playing and with headphone buttons, Left and Right jump 30 seconds back and forward. A book played to the end, or left within 30 seconds of it, is marked Finished. Wherever you pick a book, episode or album up from (Continue listening, the Podcasts tab, a show's page, the Audiobooks tab), it carries on from the same place; one already loaded in the player carries on from where the player is. Books you're part way through also show in Home's Continue listening (switch it off in Settings → Home sections). Up on Now Playing doesn't shuffle a book's files.

The sleep timer's **End of chapter** stops at the end of the chapter playing, inside an `.m4b` too, at whatever speed it plays. For music it stops at the end of the song, as End of track does.

**Chapters** come from the chapter list inside an `.m4b` or `.m4a` (Apple's chapter track, or a Nero chapter list), or for a book without one, its files: each file is a chapter. While a book plays, Now Playing shows the book's title over the chapter's, then "Author · Chapter 3 of 40", and the bar and times run through the chapter. L1 and R1 go to the next chapter and back (back starts the chapter again once you're a few seconds in, as with tracks), and Y lists the chapters, with the one playing focused; A plays from one. The tab shows which chapter you're on, as "Ch. 12 of 40 · 6 hr left".

## Playlists

Put `.m3u`, `.m3u8` or `.csv` files in a `Playlists` folder inside your music folder (`Music/Playlists/` on the SD card). They show under **Playlists** in the Library (called **Lists** when Genres also shows), and on Home, in the order the file lists them. Playlists are read again on every launch and rescan; on an empty Playlists filter, Y rescans.

In an `.m3u`, each line can be a path relative to the playlist (`../Artist/Album/01 Song.flac`), relative to the music folder (`Artist/Album/01 Song.flac`), or absolute; paths written on a PC (`C:\Users\me\Music\...`) or another device (`/storage/.../Music/...`) work too, from their `Music` folder on. Songs the library doesn't have are counted as "not found".

A `.csv` playlist, as Exportify, TuneMyMusic or Soundiiz export one, is read by its header row: each song is found by its Spotify track (a `spotify:track:` URI, an `open.spotify.com` link or a bare ID, for songs the Spotify import downloaded), then by title and artist, with the album and length telling versions apart; a title's extras, like `(From "…")` or ` - Piano Version`, are set aside when that leaves only one song and its album and length don't say it's another version. A file with a `Playlist name` column, as TuneMyMusic writes, becomes one playlist for each name in it, called by that name; rows without one make a playlist named after the file. A `Path` column works as an `.m3u` does. A song you don't have that the file gives a Spotify track for plays from Spotify instead (marked "Spotify" on the playlist's page), so the whole playlist plays as long as Spotify is set up and you're online; without Spotify those songs are skipped. Underscores in the file's name become spaces in the playlist's. An `ISRC` column, and a length in milliseconds, seconds or as `3:45`, are read too.

### Finding missing songs

On a `.csv` playlist's page with songs not found, **Start** looks for them on YouTube Music (it needs Wi-Fi and YouTube switched on). This is how a playlist from Apple Music, or any other service, comes to the Brick: export it as a `.csv` with TuneMyMusic or Soundiiz, put it in `Music/Playlists`, open it and press Start.

Each song is matched by its ISRC when the file has one, or by its title, artist and length. When the file gives no length, its album has to agree for a match to be sure. Sure matches download straight away. You check the rest on the review, as in the Spotify import: A uses a match, X shows other matches, Y skips the song, and Start goes on to the downloads. Downloaded songs are tagged with their row, so the playlist finds them after the next scan even when YouTube Music names them differently. Songs already in your library are never downloaded again.

## Making and editing playlists

- **Add a song:** press X on Now Playing, or on a song on an album's, genre's or playlist's page. Pick a playlist, or **New playlist** to name one on the keyboard (A types, X adds a space, Y saves). The song goes at the end. Songs on your SD card and Spotify songs can go in a playlist; audiobooks, podcast episodes, stations and YouTube songs not yet downloaded can't.
- **New, empty playlist:** Select on the Library's Playlists filter.
- **Edit a playlist:** Select on its page. A picks the song you're on up; Up and Down move it, A drops it, B puts it back. X takes a song out, Y renames the playlist and Start deletes it, after asking. Select again, or B, ends editing.

Every change is saved to the playlist's file straight away. Playlists you make are `.m3u8` files in `Music/Playlists`, which other players read too; Spotify songs in them are written as `spotify:track:` lines, which Boombrick streams (or plays from your copy, if you have one). Editing an `.m3u` or `.m3u8` keeps it in its file; editing a playlist from a `.csv` rewrites that file in Boombrick's own columns, with any other playlists in it kept. Songs a playlist lists that aren't on your card stay in the file.

On the Playlists filter and a playlist's page, Select edits rather than opening the Queue; Select opens it from anywhere else.

## Library management

Settings → **Library** has three views, changed with L2 and R2:

- **Duplicates:** every copy of each song you have more than once, counted as the same song when the titles match, an artist is shared and the lengths are within 3 seconds, so a live version or a remix isn't counted. Each copy says where it is: "Downloaded" for Boombrick's downloads, or its folder. At the top, **Delete all duplicate downloads** deletes every song Boombrick downloaded that you also have elsewhere in your library; your other copies stay.
- **Albums:** every album, marked "Duplicate" when all its songs are duplicates, or with how many are.
- **Songs:** every song.

X searches the view shown by title, artist, album or folder; Y goes to the matches. A deletes the song or album it's on from the SD card, after a dialog that starts on Cancel: a delete can't be undone. The song's `.lrc` lyrics go too, and any folder left with nothing but a cover in it. The library is scanned again afterwards.

## Sync with PC

B-Side for PC (Windows) keeps its library in step with the Brick's. It can sync with the Brick's card in the PC, or over Wi-Fi:

1. Put the Brick and the PC on the same Wi-Fi network.
2. On the Brick, press Menu and choose Sync with PC. It shows a four-digit code.
3. On the PC, open Devices. The Brick shows under Nearby: choose Pair and type the code. You pair only once.
4. The PC syncs while the page is open, and again each time you open it. A bar shows what it's doing and how far it's got (copying 3 of 8 songs to the PC, say), and a list below it shows each thing as it happens: plays and listening time from the PC, playlists each way, songs copied or deleted. B closes the page.

What syncs: how often you played each song and when (added up on both sides, never counted twice), time listened by day, the playlists in `Music/Playlists` (new, changed and deleted, both ways; when both sides changed the same one, the PC's wins and the Brick's is kept beside it as "Name (Brick)"), and songs on the Brick the PC doesn't have, which are copied to the same place in its music folder. Songs you delete on the PC (duplicates you cleared out, say) are listed on the PC after a sync, and deleted on the Brick too if you say so. Songs the PC already has elsewhere aren't copied back to it. Your place in each audiobook syncs too: the one listened to last, on whichever device, wins; books match by their place in the `Audiobooks` folder. Your queue stays on each device.

To make the Brick's music the same as the PC's, open the Brick on the PC's Devices page and choose **Make the Brick match this PC**. It lists what would change: songs on the Brick that the PC's music folder doesn't have are deleted from the Brick, and the PC's songs the Brick hasn't got are copied to it. Nothing changes until you confirm on the PC.

The Brick listens on the network (UDP port 47123 and TCP port 47124) only while the page is open, and answers only PCs paired with its code.

## Plex

The Plex tab plays your music from a [Plex Media Server](https://www.plex.tv):

1. On the Plex tab, press A. The Brick shows a code and a QR code.
2. On your phone, scan the QR code, or go to plex.tv/link and enter the code, signed in to your Plex account.
3. The Brick finds your server by itself and lists its music libraries.

B-Side tries every address Plex knows for your server and uses the best that answers: the one at home first, then one over the internet, then Plex's relay. To reach it through your own domain (such as `https://music.example.com`, behind a reverse proxy with HTTPS), add that address to the server's **Settings → Network → Custom server access URLs**; B-Side picks it up from your account. Plex's own Remote Access works too. The address that worked is kept, so the tab opens straight away next time.

L2 and R2 go between Albums, Recently added, Artists and Playlists. A opens an album, artist or playlist, or plays from the song you're on; Y adds a song to the queue; X searches artists, albums and songs; Select shows the account and signs out.

Each song is fetched whole before it plays, the one you chose first, then the two after it, and the next while one plays, so songs follow each other without a gap once they're fetched. Now Playing shows how far the fetch has got. Songs are kept in B-Side's own folder on the card, not in `Music`, up to 2 GB; past that, the ones played longest ago go (never ones played in the last six hours). Songs kept play without Wi-Fi. Songs in a format the Brick can't play (Ogg Vorbis, WAV, ALAC and the like) are turned into 320 kbps MP3s by the server as they're fetched. Signing out deletes the songs kept. Settings → Integrations switches Plex off.

## Bluetooth headphones

Headphones and speakers connected in NextUI's settings control playback, with the screen on or off and in background play: play/pause, next and previous play, pause and skip, and on a podcast episode skip 30 seconds back and on. On AirPods and Beats these are the taps you've set for each earbud. B-Side registers with the Brick's Bluetooth service as the media player, so headphones know whether music is playing, as their pause on taking an earbud out needs, and can show the song's title and artist.

### Bluetooth devices

Menu → **Bluetooth devices** lists the devices paired in NextUI's Settings → Bluetooth, the one you used last first, and shows which is connected. A connects or disconnects the one picked, trying three times; with Bluetooth off, A turns it on. Y looks again. New devices still need pairing in NextUI first. A function button can open the list, or **Reconnect last device** straight away, with the screen on or off: the device you used last, or until you've used one, your first headphones or speaker.

If a button doesn't seem to do anything, each command that arrives is written to the log as a `bluetooth remote` line: a button with no line never reached the Brick.

## Controls

| Button | Action |
|---|---|
| D-pad | Move |
| A | Play or open |
| B | Back |
| X | Add to a playlist (Now Playing, album and playlist pages); import the song (a Spotify playlist's or album's page); download (YouTube Music); search (Library, Spotify, Plex); start a book over (Audiobooks); move a section (Settings → Home sections) |
| A (Settings → Library) | Delete the song or album, after a dialog |
| X (Settings → Library) | Search |
| Y | Add to the queue; on Now Playing, lyrics, or an audiobook's chapters |
| D-pad Left, Right (Now Playing) | Previous and next track; 30 s back and forward in a podcast episode or an audiobook |
| A (Now Playing) | Play or pause |
| D-pad Up (Now Playing) | Shuffle on or off |
| D-pad Down (Now Playing) | Step repeat: off, all, one |
| L1, R1 | Switch tabs; on Now Playing, previous and next track, or chapter in an audiobook |
| L2, R2 | Filters in the Library, Plex, YouTube Music and Spotify search; on Now Playing and Lyrics, 10 s back and on, or hold to rewind and fast-forward |
| Start | Now Playing; on a `.csv` playlist's page with songs not found, find them on YouTube Music |
| Select | Queue; on the Audiobooks tab, the book's chapters; on the Playlists filter, a new playlist; on a playlist's page, edit it; on a Spotify playlist's or album's page, import all its songs; on the Plex tab, the Plex account |
| Menu | Quick menu: sleep timer, playback speed (audiobooks and podcasts), play in background, Bluetooth devices, Sync with PC, Settings, quit |
| Menu, Menu (double tap) | Home tab, at its top |
| Menu + Volume up, down | Brighter, dimmer: NextUI's levels 0 to 10, kept after you quit |
| Menu + Start | Quit |
| Power | Screen off and on; hold for a second to power off |
| F1, F2 | The two lit function buttons: whatever Settings → Function keys sets for a single press, a double press, a long press and both together, from any screen (nothing, until you choose) |

With the screen off, L1 and R1 skip back and on, and A plays or pauses; with Settings → D-pad skips with the screen off, Left and Right skip too. Locked, none of them do. Each screen shows its buttons along the bottom.

## Files

On the SD card:

| What | Where |
|---|---|
| The app | `Tools/tg5040/Boombrick B-Side.pak/` |
| Your music | `Music/` |
| Playlists | `Music/Playlists/` |
| Audiobooks | `Audiobooks/`: a file or a folder for each book |
| Downloads | `Music/Boombrick/<Artist>/<Album>/`, shared with the original Boombrick |
| Library, settings, covers, lyrics, downloader, Spotify sign-in | `.userdata/tg5040/Boombrick B-Side/` |
| Plex sign-in, and the songs fetched from Plex | `.userdata/tg5040/Boombrick B-Side/plex/` |
| PCs paired for Sync with PC, and the Brick's sync id | `.userdata/tg5040/Boombrick B-Side/bside-sync.json`, `bside-device.json` |
| Log | `.userdata/tg5040/logs/Boombrick B-Side.txt` |

Settings → Storage shows how much room the caches take and clears them. Your music and downloads are never touched.

An empty file named `perf` in the app's folder (`Tools/tg5040/Boombrick B-Side.pak/`) turns on perf mode, which logs launch times and, every 10 seconds, memory, CPU and frame times.

## Building

Development happens on Linux. On Windows, use WSL with Ubuntu 24.04.

```
bash scripts/setup-wsl.sh   # once: Go, SDL2 headers, build tools
make test
make run                    # desktop window at 1024x768
```

The device build needs Docker:

```
make pak VERSION=0.7.5      # dist/Boombrick-B-Side.pak.zip and dist/Boombrick-B-Side-PakStore.zip
```

On the desktop the keyboard stands in for the Brick's buttons:

| Brick | Keyboard |
|---|---|
| D-pad | Arrow keys |
| A, B, X, Y | K, J, I, U |
| L1, R1 | Q, E |
| L2, R2 | 1, 3 |
| Start, Select | Return, Tab |
| Menu | Escape |
| Power | P (holding it quits) |
| F1, F2 | F1, F2 |
| Volume down, up | -, = |

`BOOMBRICK_PERF=1 make run` turns on perf mode.

### Releasing

Add a section for the version to [CHANGELOG.md](CHANGELOG.md) and set the same version in `pak.json`, then publish a GitHub release with a tag such as `v0.7.6` (`V0.7.6` works too, from v0.7.5 on, but Bricks on older versions only see a small v). The Release workflow builds the zips with that version and attaches them to the release, with their `SHA256SUMS`. Bricks running an older version are offered it in Settings.

A tag with a suffix, such as `v0.8.0-beta.1`, is published as a pre-release, which Settings never offers: it is for testers, who install it by hand.

## Support

Boombrick is ujjwal313's work and free. If you'd like to help keep it going, you can [buy them a coffee](https://buymeacoffee.com/ujjwal_).

## Licence

GPL-3.0, as the original. See [LICENSE](LICENSE) and [NOTICE](NOTICE).
