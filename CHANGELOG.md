# Changelog

All notable changes to Boombrick. Versions match the release tags.

## [v0.7.20]

- New Plex tab: play the music on your Plex Media Server, at home or away. Press A on the tab and enter the code it shows at plex.tv/link on your phone (or scan its QR code); the Brick then finds your server by itself. It uses the best address that answers: at home first, then over the internet, then Plex's relay. To use your own domain, add it to the server's Settings → Network → Custom server access URLs, and B-Side picks it up; Plex's Remote Access works too. L2 and R2 go between Albums, Recently added, Artists and Playlists; A opens or plays, Y queues a song, X searches artists, albums and songs, and Select shows the account, with Sign out. Each song is fetched whole as it plays, with the next two ahead, and kept on the card (up to 2 GB, the ones played longest ago going first), so songs play gapless once fetched and keep playing offline. Songs in formats the Brick can't play are turned into MP3s by the server. Plex can be switched off in Settings → Integrations, and its tab hidden in Settings → Top tabs.

## [v0.7.19]

- Find a playlist's missing songs on YouTube Music. On a `.csv` playlist's page, Start looks for the songs you don't have on YouTube Music and downloads them, as the Spotify import does: sure matches download straight away, and you check the doubtful ones. This brings Apple Music playlists to the Brick: export them as a `.csv` with TuneMyMusic or Soundiiz, put the file in `Music/Playlists`, open the playlist and press Start. The playlist finds the downloaded songs after the next scan, even when YouTube Music names them differently. Spotify can be off; YouTube needs to be on.
- `.csv` playlists: an `ISRC` column is read, for surer matches, and lengths in seconds or as `3:45`, besides milliseconds.
- The Spotify import keeps matching with Spotify switched off, as long as YouTube is on.

## [v0.7.18]

- Sync with PC: B-Side for PC can make the Brick match its library. On the PC, open Devices, then the Brick, then Make the Brick match this PC. It shows what would change first: the songs on the Brick that aren't in the PC's music folder, which are deleted from the Brick, and the PC's songs the Brick hasn't got, which are copied to the same folders on it. Nothing changes until you say so there. The Brick's sync page shows each song as it goes, and the library updates when it's done. Keep the page open until then. Needs B-Side for PC pc-29 or newer.
- Quick menu: Screen off is gone (Power turns the screen off), and the menu now fits above the button hints. When it has more rows than fit, they sit closer together, and the rest scroll into view.
- Double-tap Menu to go to the Home tab, at its top, from anywhere.

## [v0.7.17]

- Sync with PC moved to the quick menu (Menu), out of Settings, and is easier to follow. A bar shows what the sync is doing and how far it's got, such as copying 3 of 8 songs to the PC, and a list under it shows each thing as it happens: plays and listening time from the PC, playlists sent each way, songs copied to the PC or deleted as on the PC. B closes the page and goes back to what you were doing. The PC's own steps need B-Side for PC pc-27 or newer; older PCs still sync, and the list still fills in.
- Sync with PC: audiobook places sync too. Wherever you listened last, on the Brick, the PC or the RP5, is where each book picks up on the others after a sync: the part, the time into it, and whether you finished it. Books match by where they are in the Audiobooks folder, so keep the same folders on each. Needs B-Side for PC pc-28 or newer.

## [v0.7.16]

- Sync with PC: songs you delete on the PC can be deleted on the Brick too. After a sync, B-Side for PC lists the songs that are gone from its music folder but still on the Brick (deleted there, or extra copies of songs it keeps elsewhere, as when you clear out duplicates) and asks before deleting them; their lyrics go with them, and a folder left empty. Songs on the Brick that the PC already has elsewhere are no longer copied back to it.

## [v0.7.15]

- Settings: Sync with PC. With the Brick on Wi-Fi and this page open, B-Side for PC finds the Brick under Devices → Nearby; pair it once with the four-digit code the page shows. The PC then syncs while the page is open, as it does when the Brick's card is in the PC: plays and listening time are added up on both (never counted twice), playlists go both ways (when both changed one, the PC's wins and the Brick's is kept beside it as "Name (Brick)"), and songs new on the Brick, YouTube downloads among them, are copied to the PC. The page says how the sync went. Nothing listens on the network once you leave it.
- Lock / unlock works with the screen off. Whichever press it's set to (F1 + F2 together, say) now unlocks the buttons with the screen off, and the same press locks them again, without turning the screen on. Nothing else does anything while they're locked. A quiet two-note sound says which happened: rising as they unlock, falling as they lock. It plays over the music if something's playing, and on its own if not.

## [v0.7.14]

- Settings: Save power with the screen off. With it on, B-Side puts the CPU in NextUI's power-save mode while the screen is off: the conservative governor, up to 1.2 GHz rather than 1.8 GHz. The usual mode comes back when the screen comes on, and when you quit. Music needs only a fraction of the CPU, so it plays as before, but play, pause and skip may react a little later with the screen off. It's off until you switch it on.
- Settings: D-pad skips with the screen off. With it on, Left and Right on the D-pad go to the previous and next track while the screen is off, as L1 and R1 already do, and by chapter in an audiobook. Holding one down doesn't keep skipping. With Lock buttons with the screen off on, the lock wins and they do nothing. It's off until you switch it on.
- Spotify search now works like the Library's search. Everything found shows beside the keyboard as you type, artists first, then albums, then songs, under All, Songs, Albums and Artists, each with its count. L2 and R2 go round them from the keyboard or the results, wrapping at the ends. A plays the songs found from the one you're on, or opens an album or artist; Y queues a song; X imports a song, or a whole album. The keyboard's Search key goes to the results, and the separate results screen Start opened is gone.
- Spotify playlist and album pages, Latest releases' among them, now match the Library's album pages. They have no Play or Shuffle buttons and open on the first song. A plays from the song you're on, Y queues it and X imports it. Select imports them all, which X on the Play button used to do.
- The LEDs no longer stay green after unplugging with B-Side open. B-Side now keeps the lights to NextUI's rules while it runs, as NextUI's own apps do. They breathe green while charging and go back to the lights set in NextUI's Settings when you unplug, or once the battery's full. They also blink orange below 20% and red below 10%. It checks every few seconds, with the screen on or off.

## [v0.7.13]

- Spotify search is now Boombrick's own, from its 0.7.0 release, in place of B-Side's, which didn't work. X on the Spotify tab opens it. The top songs show as you type, and Start shows everything found; L2 and R2 switch between Songs, Albums and Artists. A plays the songs found from the one you're on, Y adds a song to the queue and X imports it to your downloads. An album opens like a playlist, and an artist has a page of their own, with their top songs and albums.
- Status bar: a lightning bolt shows on the battery icon while the Brick is charging, and while it's full on the charger.

## [v0.7.12]

- Library search: L2 and R2 go round what the results show: All, Songs, Albums, Artists, each with how many it found, from the keyboard or the results.
- Function buttons: Search, which opens the Library's search, is a new action for F1, F2, both together and the double taps.
- Settings: the five function button rows are now one, Function keys, which opens a page of their own. L1 and R1 go between its tabs, F1, F2 and F1 + F2; F1 and F2 each have Single press and Double press, and F1 + F2 has Pressed together. A opens a row's actions and Left and Right choose one, as before. The row says how many are set. Lock buttons with the screen off stays on the main list, under it.
- Function buttons: a long press. Settings → Function keys has a Long press row for F1 and for F2: hold the button half a second and its action runs, while you're still holding it, and letting go then does nothing more. With one set, that button's single press acts as you let it go rather than as you press it.
- Bluetooth devices: the quick menu (Menu) has a Bluetooth devices row, which lists the devices paired in NextUI, the one you used last first, with which is connected. A connects or disconnects one, trying three times before giving up; with Bluetooth off, A turns it on. Y looks again. It's the Bluetooth Reconnect tool, built in.
- Function buttons: two more actions, Bluetooth devices, which opens the list, and Reconnect last device, which connects the device you used last (or, the first time, your first headphones or speaker), turning Bluetooth on if it's off. Reconnect works with the screen off too, and says how it went once the screen is on.

## [v0.7.11]

- Function buttons: the Brick's two lit buttons, F1 and F2, now do what Settings → F1 button and F2 button set: nothing (as before), play or pause, next or previous track, back or forward 30 seconds, shuffle, repeat, step the sleep timer, screen off and on, add the song playing to a playlist, open Now Playing, go to the album of the song playing (your copy of a Spotify song's album, or an audiobook's chapters), shuffle all your songs (with the screen off too), step the playback speed of an audiobook or podcast, open the lyrics or the queue, go to the artist of the song playing, or lock and unlock the buttons for when the screen is off. In an audiobook, Next track and Previous track go by chapter. They work from any screen; with the screen off, those that act on the music do too. Settings → F1 + F2 together gives pressing both at once an action of its own; with one set, F1 and F2 alone act as they're let go rather than pressed, so a press of both doesn't do theirs too. Settings → F1 double tap and F2 double tap give tapping a button twice an action of its own; with one set, a single tap waits a moment (0.3 s) to be sure no second is coming.
- Settings → Lock buttons with the screen off: switched on, no button does anything while the screen is off, so nothing skips or pauses in a pocket. Power turns the screen back on (Menu, on Knulli, where the firmware keeps Power), and Bluetooth headphone buttons work as ever. While it's on, a lock shows in the status bar, left of the Wi-Fi icon.
- Bluetooth: after 30 seconds paused, Boombrick lets go of the sound output, and opens it afresh when you play on. Headphones that end their stream while it sits idle could otherwise come back silent after a long pause. Playing on after a long pause may take a moment longer to start, as the headphones pick up again.

## [v0.7.10]

- Home: a Stats row. Music played (the time you've actually listened, counted from now on), songs played, your listening streak in days, your top artist and top song with their plays, then your library: its length in hours, and how many songs, albums, artists, genres and playlists it holds, and audiobooks finished. Each is a card with an icon. Stats is in Settings → Home sections, after Most played.
- Times of an hour or more show the hours: 1:15:12 rather than 75:12, on Now Playing, in song lists, the queue and an audiobook's chapters.
- One place for where you are: picking something up from Home's Continue listening, the Podcasts tab, a show's page or the Audiobooks tab now always carries on from the same place. Something already loaded in the player, playing or paused, carries on from where the player is, rather than going back to the place last saved. An audiobook's place is read as kept at the moment you press A, not as it was when the row was drawn. A podcast episode's place is put in every list on the Brick as soon as it's kept (its show's page, Your Episodes and Continue listening, which it moves to the top of, or leaves once finished), before Spotify hears of it and even offline.

## [v0.7.9]

- Podcasts: Spotify's audiobooks no longer show as podcasts, on the Podcasts tab, in Home's Podcasts row or among episodes in Continue listening. Spotify keeps them as shows; Boombrick now leaves out any it marks as an audiobook, and their chapters. The lists already kept on the Brick follow once the Podcasts tab next asks Spotify.
- Home: Recently played and Most played show as soon as they're switched on, with a "Nothing yet" card until a song counts, rather than staying hidden until then.

## [v0.7.8]

- Audiobooks: a new Audiobooks tab, after Podcasts, lists the books in the `Audiobooks` folder at the top of the SD card: each `.m4b` (or `.m4a`, `.mp3`, `.flac`, `.opus`) file, or each folder of them, as one book. A plays a book from where you left it, five seconds back; X starts it over; Y looks for new books. Your place is kept every 15 seconds while it plays, and when you pause, change chapter, play something else or quit, background play included. Books in progress come first, with the time left and how far through; finished ones last. Left and Right on Now Playing, and headphone skips, jump 30 seconds in a book, as in a podcast episode.
- Playback speed: audiobooks and podcast episodes play at 0.75×, 0.9×, 1×, 1.1×, 1.25×, 1.5×, 1.75× or 2×, with voices at their own pitch. Menu's quick menu has a Playback speed row while one plays: Left and Right make it slower and faster. The speed is kept for next time, in background play too, and Now Playing shows it beside the format. Music, stations and everything else always play at 1×.
- Playlists: make and edit them on the Brick. X on Now Playing, or on a song on an album's, genre's or playlist's page, adds it to a playlist or to a new one named on the keyboard; Select on the Library's Playlists filter makes an empty one. Select on a playlist's page edits it: A picks a song up to move it, X takes it out, Y renames the playlist, Start deletes it. Changes save at once. New playlists are `.m3u8` files in `Music/Playlists`, with Spotify songs as `spotify:track:` lines; a `.csv` playlist edited is written again in Boombrick's own columns, keeping the file's other playlists and the songs not found.
- Audiobooks: the sleep timer has End of chapter, which stops at the end of the chapter playing, inside an `.m4b` too and at any speed; for music it stops at the end of the song. Books you're part way through show in Home's Continue listening, most recently heard first with the rest, and A picks one up; Settings → Home sections switches them off. Up on Now Playing no longer shuffles a book's files, and its hints show L1 R1 for chapters instead of shuffle and repeat.
- Home: Recently played and Most played rows, the 12 songs you played last and most, from your SD card and from Spotify. A song counts once you've heard half of it, or 30 seconds of a longer one, background play included; audiobooks, podcasts and stations don't count. A plays the row from that song, Y queues it. Both are in Settings → Home sections, under Continue listening.
- Settings: a Top tabs page switches each tab after Home and Library on or off: Spotify, Podcasts, Audiobooks, YouTube, Downloads and Radio. A tab switched off is only hidden; Spotify stays signed in and its songs in your playlists and on Home still stream. Switching a service off is still Settings → Integrations.
- Audiobooks: chapters, read from inside `.m4b` and `.m4a` files (Apple's chapter track or a Nero chapter list), or one for each file of a book that's a folder. Now Playing shows the book's title over the chapter's and "Author · Chapter 3 of 40", with the bar and times running through the chapter. L1 and R1 go to the next and previous chapter; Y lists the chapters, as Select does on the Audiobooks tab, and A plays from one. The tab shows the chapter you're on.

## [v0.7.7]

- Hotkeys: hold Menu and press volume up or down to make the screen brighter or dimmer, through NextUI's levels 0 to 10, which NextUI keeps after you quit; Menu and Start quits Boombrick. Menu alone still opens the quick menu.
- Everywhere: the selected card's or row's title and subtitle, when too long, scroll to show the rest half a second after it's selected, as on Now Playing: on Home, in the Library, Spotify, Podcasts, YouTube Music and Settings lists. Frames are drawn only while a line slides.
- Now Playing: a title, artist or album too long for the screen scrolls left to show the rest, after resting at its start for a couple of seconds, then starts again, rather than being cut off with "…".
- Spotify: X on the Spotify tab searches Spotify for songs, albums and artists. Type on the keyboard, then Search (or Y); each search goes to Spotify, so typing alone asks nothing. A on a song plays the songs found from it and Y queues it; A on an album or an artist opens its songs. Searching uses Spotify's Web API with your sign-in; if Spotify limits it, the screen says so.
- Home: a Latest releases section shows the newest albums, EPs and singles of the artists you follow on Spotify, from the last six months, newest first, each card its title over its artist. A opens one's songs, to play or queue as a playlist's. It's checked every six hours, and switched on or off, and moved, in Settings → Home sections.
- Play in background: says "Starting background play…" while the background player starts, which takes up to 20 seconds on a Spotify song or a station, with the buttons waiting meanwhile; before, nothing showed and it could look frozen. Quitting no longer waits without end on the headphone controls or on podcast places going back to Spotify, either of which could keep Boombrick from closing, as after handing the music over, when it froze with the music playing on. Should anything else hold quitting up for 10 seconds, Boombrick logs what was stuck and exits anyway. The hand-over and quitting are logged, with how long each took.
- Settings → Library: X searches the view shown, Duplicates, Albums or Songs, by title, artist, album or folder, on the on-screen keyboard. Y or Right goes to the matches, where A deletes one as on the list.
- Home: Random albums picks albums of three songs or more, before singles. A song downloaded on its own is an album of one, so a library with many made a row of singles; they now only make up the row when there aren't six bigger albums.

## [v0.7.6]

- Settings: a Library page manages the music on the card. Duplicates lists every copy of each song the library has more than once (same title, an artist in common, lengths within 3 seconds), with Delete all duplicate downloads at the top: every song Boombrick downloaded that you also have elsewhere in your library. Albums marks albums that are duplicates; Songs lists every song. A deletes the song or album from the SD card, after a dialog that starts on Cancel. Lyrics files and folders left empty go with them, and the library is scanned again.
- YouTube Music: songs you already have, from a download or anywhere else in your music folder, are marked "In library" with a tick, and downloading skips them, saying how many it skipped; X again on the same songs downloads them anyway. Playing or queueing such a song plays your copy instead of downloading it. A song counts as yours by its title and artist, with its album or length agreeing.
- Podcasts: a show with more than 200 episodes lists its newest 200, as "Latest 200 episodes". Shows Spotify lists oldest first, as Sacred Symbols, listed their first 200 instead.
- Playlists: TuneMyMusic's `.csv` exports work. Their bare Spotify IDs find the songs the Spotify import downloaded and stream the rest, and a file holding several playlists becomes one playlist for each, named as in the file. Spotify links in a `.csv` work too.
- Playlists: a song matched by its title without extras, as "Aquatic Ambience" for "Aquatic Ambience (From …)", is no longer taken for a version on another album or of another length; it streams from Spotify, or counts as not found.

## [v0.7.5]

- Updates: a release tagged with a capital V, as `V0.7.6`, is offered like `v0.7.6`, and its files are built for it.
- Settings: Home sections reorders Home's rows. X picks a section up, Up and Down move it, A drops it there and B puts it back. Podcast episodes stay with Continue listening. Home follows at once.
- Bluetooth headphones and speakers control playback: play/pause, next and previous from their buttons or taps (AirPods' and Beats' included) play, pause and skip, with the screen on or off and in background play; on a podcast episode they skip 30 seconds. Boombrick registers with BlueZ as the media player, so headphones know whether music is playing, as their pause on taking an earbud out needs, and see the track's title and artist. Each command is logged as a `bluetooth remote` line.
- Home: Random albums shows each album's title and artist under its cover, on cards like Continue listening's.

## [v0.7.4]

- Settings: Home sections switches each of Home's rows on or off: Continue listening (and, separately, the podcast episodes in it), Shuffle, Random albums, Playlists, Spotify playlists, Podcasts, Radio and Recently added. All are on at first. With every one off, Home says where to turn them back on.
- Home: a Shuffle row under Continue listening has one card, All songs: A plays every song on the SD card shuffled, as Shuffle all songs in the Library does, and Y queues them all.
- Home: a Playlists row shows the Library's playlists; A opens one, Y queues it. A Podcasts row shows the shows you follow on Spotify; A opens a show's episodes.
- Playlists: `.csv` files in Music/Playlists are playlists too, as Exportify, Soundiiz or TuneMyMusic export them. Songs are matched by the Spotify track the import downloaded, then by title and artist, with album and length to tell versions apart. Songs not in the library play from Spotify, in their place in the playlist, when the file gives their Spotify track (as Exportify's do) and Spotify is set up and online; the rest count as not found.
- Home: Random albums, under Continue listening, shows six albums from your library picked at random each time the app opens. They stay the same while it runs; one gone in a rescan is replaced. A plays an album, Y queues it.
- Home: Continue listening includes the Spotify podcast episodes you have started, on any device, beside your albums, the most recently played first, up to six in all. A carries on where you left off.
- Settings: Clock shows the time at the top left on the 24-hour clock (14:30) or the 12-hour (2:30 PM).
- Settings: Album view chooses how the Library shows albums: a 4 × 2 grid with small covers (the default), 3 across with big covers as in Boombrick, or a list like Songs, with each album's artist and year. It changes at once, staying on the album you were on.

## [v0.7.3]

- Settings checks this fork's releases for updates. Versions 0.7.0 to 0.7.2 asked the original Boombrick's, so their Update button can't install B-Side, and stalls; install 0.7.3 from its zip once, and updates work from Settings after that.

## [v0.7.2]

- Library: Albums shows a grid of four across and two down, with smaller covers and each title and artist running the column's width.
- Choosing something to play (a song, an album, a playlist, an episode, a station) opens Now Playing. B goes back to where you were.
- Podcasts: a new Podcasts tab, beside Spotify, for the podcasts on your Spotify account. Continue lists the episodes you are part way through on any device, Shows the podcasts you follow (each opening to its episodes, newest first), and Your Episodes the ones you saved. Episodes play from where you left off, and your place goes back to Spotify as you listen, so your phone picks up from there. On Now Playing, Left and Right jump 30 seconds back and on during an episode. Episodes Spotify only links to, rather than hosts, show "Not playable yet".
- Album, genre and playlist pages: the Play and Shuffle buttons are gone. The page opens on the first track; A plays from the focused track, Y queues it.

## [v0.7.1]

- Internet radio is back, as in Boombrick 0.6.0: the Radio tab, saved stations on Home, and its switch in Settings.
- Now Playing: the Lyrics button under the controls is gone; Y Lyrics shows in the hint bar when a song has lyrics.
- Now Playing: Up on the D-pad switches shuffle and Down steps repeat. X no longer does anything there.
- Now Playing: play/pause is no longer highlighted all the time. Like the other controls, it flashes when its button is pressed.

## [v0.7.0]

Forked from Boombrick 0.6.0.

- Named Boombrick B-Side, so it installs beside the original Boombrick: its own pak folder, `Tools/tg5040/Boombrick B-Side.pak`, its own library and settings, and its own log. The first launch scans the music afresh.

- Now Playing: Left and Right on the D-pad are the previous and next track, A plays or pauses, X switches shuffle, and Up or Down steps repeat. Focus no longer moves along the controls; the one pressed flashes.
- Library: X opens a search. Type on the keyboard and artists, albums and songs that match show beside it as you type, ignoring case and accents. Right or Y goes to them: A plays a song (the rest of the songs found follow it) or opens an artist or album, Y queues, and X on an artist shuffles them. B goes back to the keyboard, deletes, and with nothing typed closes the search. Shuffling an artist from the Library list is now on the artist's page (X), and a genre's on its Shuffle button.
- Library: a Playlists filter (Lists when Genres shows too) lists the .m3u and .m3u8 files in Music/Playlists. A opens one as a page with Play and Shuffle, Y queues it. Entries can be relative or absolute paths, from a PC or another device; ones not in the library count as not found.
- Library: the Songs list starts with a Shuffle all songs row. A plays every song in the library shuffled; Y queues them all. Only the library's files play: the Music folder and its downloads, never Spotify streams.
- Internet radio is removed: no Radio tab, Home row or Settings switch.
- NextUI only: the CrossMix and Knulli builds are gone.
- Settings checks this fork's releases for updates, so an update never puts upstream's build back.

## [v0.6.0]

### Added

- **Radio:** a new Radio tab plays internet radio from Radio Browser, a free directory of stations that needs no account.
  - Browse the most played stations, or stations by country or by genre, or search for a station by name.
  - Press Y on a station to save it. Saved stations come first on the tab and get a row of their own on Home.
  - A station plays with the list it came from, so L1 and R1 step to the next station.
  - Now Playing shows the station's logo and the song it is playing, with a Live mark where the progress bar would be.
  - MP3 and AAC stations play, AAC+ included. If a stream drops, Boombrick connects again by itself, and gives up after 2 minutes.
  - Pause stops the stream, and Play picks it up live.
  - Stations play on with **Play in background** too.
- **Radio switch:** Settings' Integrations page has a switch for Radio. With it off, the Radio tab and Home's Radio row are hidden.

### Changed

- While a station plays, the sleep timer offers only its timed choices, as a station has no end.
- The Spotify badge on Now Playing dims while you're offline.

## [v0.5.3]

### Added

- **Integrations:** Settings has a new Integrations page where you can switch Spotify and YouTube off if you don't use them. An integration switched off takes its tabs and settings with it and does no work in the background: Spotify's helper isn't started, and nothing is searched or downloaded from YouTube. Your sign-in, playlists, download queue and imports are kept, and downloaded songs stay in the Library, so switching it back on brings everything back at once.
- **Import one song:** on a Spotify playlist's page, X on a song imports just that song to your downloads. X on the playlist's buttons still imports the whole playlist.

### Changed

- **Tab row:** L1 and R1 sit at the edges of the screen. When the tabs don't all fit, their names scroll between L1 and R1 to keep the tab you're on in view, fading out at the edges. R1 on the last tab goes to the first, and L1 on the first to the last.
- Songs from an integration that is switched off are skipped in the queue, with "Spotify is off" or "YouTube is off". The song playing and the downloads under way when you switch it off finish first. Spotify songs you've imported still play from their downloads when **Prefer downloaded copies** is on.

### Fixed

- **Spotify accounts Spotify won't stream to:** Spotify gives some accounts, Premium ones too, no songs at all. Their songs waited with "Spotify needs a break" and then stopped. They are now skipped with "Spotify won't stream to this account", and the rest of the queue plays.
- The R1 button at the right of the tab row was cut off.

## [v0.5.2]

### Fixed

- **Bluetooth headphones:** with some headphones, such as AirPods and UGREEN's, nothing played, and quitting froze the Brick until it was restarted. Boombrick now makes every call to the sound card from one thread, which fixed it with AirPods.
- When the sound card stops taking audio for 3 seconds, playback pauses instead of hanging. Press play to try again.
- Quit and **Play in background** no longer wait on a sound card that has stopped answering. Quit closes Boombrick within 2 seconds, and Play in background says "Couldn't play in the background" and Boombrick stays open.
- The log names the sound device Boombrick opens, and any call to the sound card that takes more than a second, to help track down sound problems.

## [v0.5.1]

### Fixed

- **YouTube Music in Europe, the UK and Switzerland:** search could show "No results" for everything. Boombrick now answers YouTube's question about cookies with each request, as yt-dlp and other YouTube Music apps do.
- When YouTube Music answers a search in a form Boombrick can't read, Boombrick searches with yt-dlp instead, or says YouTube Music isn't answering as expected, rather than showing "No results".
- **Spotify on a free account:** Spotify streams to Premium accounts only, so a free account's songs waited with "Spotify needs a break" and then played nothing. They are now skipped with "Spotify songs need Spotify Premium", and the rest of the queue plays.

## [v0.5.0]

### Added

- **Every script:** titles, artists, albums and lyrics in Japanese, Chinese, Korean, Arabic, Hebrew, Thai, Hindi and the other main Indian scripts are drawn in their own letters instead of boxes, joined and right to left where the script is, and so are emoji, in one colour. Boombrick downloads a script's font the first time it shows up, in the Library after a scan, in lyrics or on screen: about 1 to 2 MB for Chinese, Japanese or Korean, about half a megabyte for emoji, and under 100 KB for each of the others. Fonts stay on the SD card; until the Brick is online that first time, the letters show as boxes. Settings' Storage page shows the fonts' size, and Clear caches removes them.
- **Rewind and fast-forward:** on Now Playing and Lyrics, L2 and R2 jump back or ahead 10 seconds. Hold one and the time runs on, faster the longer you hold it, while the song keeps playing; let go and it carries on from there.

### Changed

- The first launch after updating reads every song's tags again, to find the discs of albums on more than one. On a big card this takes about as long as the first scan, and the Library works meanwhile.
- Chinese and Japanese lyrics wrap between characters, and a title too long for its place is shortened between whole characters, never inside an emoji or a letter with its accents.

### Fixed

- Albums on more than one disc stay one album, in disc order. Disc folders named like `Disc 1 - Title`, `CD2 (Bonus)`, `Disc 2 of 2` or `[Disc 1]` count as discs, and so does an album name that ends with its disc, as `Album (Disc 1)`, `Album [CD2]` or `アルバム（Disc 1）`, whether it is the folder's or the album tag's. The disc these give wins over a disc tag, so discs that were each tagged as disc 1 of 1 no longer mix their tracks. Disc and track numbers tagged with a space before them, or as `DISC`, are read too.
- The Downloads tab's storage card no longer shows a wrong, even negative, size for your music while the first scan after an update reads every song again.

## [v0.4.1]

### Fixed

- **Play in background** works with a USB-C DAC. Boombrick now lets go of the sound card before it hands the music over, so the background player can open the DAC instead of failing with "Couldn't play in the background".

## [v0.4.0]

### Added

- **Genres:** the Library has a Genres filter after Songs (L2/R2), listing the genres your songs are tagged with, each with its number of songs and their time. A opens a genre's songs, by artist, with Play and Shuffle; Y adds them to the queue. A song tagged with several genres is in each of them. Without genre tags, the filter isn't shown.
- **Shuffle an artist:** X shuffles all of an artist's songs, on their page and in the Library's Artists list. In the Genres list, X shuffles a genre.
- **Knulli:** Boombrick now runs on Knulli as well as NextUI and CrossMix. `Boombrick-Knulli.zip` installs it under Ports. Unzip it at the root of the SHARE partition; your music goes in SHARE's `music` folder, and Boombrick's data and log stay in `roms/ports/boombrick`.
- On Knulli the buttons follow Knulli's own mapping of the pad, so they match on the Brick and the Brick Pro. Function, the Brick's Menu button, opens the quick menu, and Function and Start together quit, as in Knulli's other ports. Power stays Knulli's: turn the screen off from the quick menu, and any button but A, L1 and R1 turns it back on.
- Knulli's battery saver no longer mutes the music or puts the Brick to sleep while Boombrick is open or playing in the background.

### Changed

- The first launch after updating reads every song's tags again to find its genres. On a big card this takes about as long as the first scan, and the Library works meanwhile.

### Fixed

- The SD card's numbers count your music from the first launch, and again after every scan, instead of only once a download finishes.

## [v0.4.0-beta.2]

A beta for testers: neither Settings nor the Pak Store offers it, and it is installed by hand.

### Fixed

- **Knulli:** Function, the Brick's Menu button, opens the quick menu, with Play in background and Quit. Boombrick took the button's own press for a second button and never opened it.
- On Knulli, Function and Start together quit Boombrick, as they do Knulli's other ports, and the queue is saved.
- The SD card's numbers count your music from the first launch, and again after every scan, instead of only once a download finishes.

## [v0.4.0-beta.1]

A beta for testers: neither Settings nor the Pak Store offers it, and it is installed by hand.

### Added

- **Knulli:** `Boombrick-Knulli.zip` installs Boombrick under Ports. Unzip it at the root of the SHARE partition; your music goes in SHARE's `music` folder, and Boombrick's data and log stay in `roms/ports/boombrick`.
- On Knulli the buttons follow Knulli's own mapping of the pad, so they match on the Brick and the Brick Pro. Power stays Knulli's: turn the screen off from the quick menu, and any button but A, L1 and R1 turns it back on.
- Knulli's battery saver no longer mutes the music or puts the Brick to sleep while Boombrick is open or playing in the background.

## [v0.3.3]

### Fixed

- Scrolling down Settings to the Downloader card no longer leaves the screen jumping up and down, and each row scrolls just into view instead of past it.

## [v0.3.2]

### Added

- **Pak Store:** Boombrick's first release for NextUI's Pak Store. Each release now comes with `Boombrick-PakStore.zip`, the NextUI app as the store installs it, into the same folder as an install by hand, so your library and settings carry over.

### Fixed

- **Play in background** with a Spotify song gives the background player up to 15 seconds to sign in to Spotify, instead of 5, so a weak Wi-Fi signal no longer fails it with "Couldn’t play in the background".
- A background player that doesn't start in time is asked to stop instead of being killed, so it lets go of the sound card and its Spotify helper. Playing in the background again no longer fails because the sound card is busy.
- When the sound card fails, the log says so, with the programs that have it open.

## [v0.3.1]

### Changed

- **New type:** Outfit for headings and Figtree for everything else, in place of Cormorant Garamond and Lora. Times, counts and percentages still line up.
- Titles in Cyrillic, Greek and Vietnamese are drawn in Noto Sans wherever Outfit and Figtree have no letters for them, a word at a time, so a word never mixes two fonts.
- Lighter on the battery: with the screen off, Boombrick no longer reads the battery, Wi-Fi, Bluetooth or volume, and the background player checks on the music once a second instead of four times. The volume is read quickly only after a button press.
- Smoother: Home, Library, Queue, Now Playing, Lyrics and Settings no longer allocate memory each frame, and album backgrounds take a sixteenth of the memory they did.
- Playing or skipping to a song no longer freezes the screen while a slow card opens its file, and an MP3 without a length header starts at once instead of after the whole file is read.
- Songs at 44.1 kHz, most music and all of Spotify, take half the work to play.
- Big covers are made about four times faster.
- A song played while it downloads starts sooner: its lyrics are looked up while its cover is fetched.
- Importing a big Spotify playlist no longer slows the Brick down as songs are matched: each saves only itself.
- Boombrick keeps less in memory: Spotify playlists you haven't looked at lately, songs downloaded before today, and streams the Spotify helper has finished with.
- About 1 MB smaller to download and 2.8 MB smaller on the card.

### Fixed

- An album whose cover inside the file is damaged or too big shows the folder's cover instead of none.
- Albums asked for from YouTube Music's results keep downloading while an artist's page is open.
- Settings keeps showing an update that's ready to install when a check for a newer one fails.
- Seeking to the very end of a Spotify song no longer plays it again from the top.
- Signing out of Spotify while a playlist loads no longer brings that account's playlist back after a restart.
- The import's playlist picker updates its size estimate when a playlist's songs arrive.

### Security

- Releases are built with Go 1.27.2, and the image and text libraries are updated with their fixes.
- Covers are made only from JPEG, PNG and WebP pictures; other formats are refused.

## [v0.3.0]

### Added

- **Play in background** (quick menu): the music goes on after you leave Boombrick, as while you play a game, with the volume keys setting both. Spotify keeps streaming. Opening Boombrick again takes the music back where it got to, with the sleep timer's time left. Downloads wait for Boombrick, so songs still downloading are skipped meanwhile.
- **Volume on screen:** the volume buttons show the level in Boombrick, since NextUI's own overlay is hidden while it's open.

### Changed

- The Spotify tab's library runs the full width: the "Take it offline" card is gone. Y still imports a playlist.

### Fixed

- Spotify songs show their lyrics, from LRCLIB or from a copy an import downloaded, instead of "No lyrics for this song".
- A sleep timer that ends while a Spotify song is still opening stops it, instead of letting it play on.
- Quitting while a Spotify song is still opening keeps its place in the queue, instead of starting it again from the top next time.

## [v0.2.1]

### Fixed

- Signing in to Spotify on the Brick no longer stays on "Getting a code…": the Spotify helper brings its own CA certificates, as Boombrick does, since the Brick has none.
- A Spotify sign-in that fails says so, with Try again, and a certificate that can't be checked is no longer taken for being offline.

## [v0.2.0]

### Added

- **Spotify** (Premium): sign in with a code or a QR code on your phone, then play Liked Songs and your playlists, Spotify's own mixes included, in the same queue as your music. Streams play at 96, 160 or 320 kbps (Settings → Streaming quality) and are levelled like your files. Home shows your Spotify playlists, and Settings the account, with Sign out.
- **Spotify import:** Y on the Spotify tab, or X on a playlist, downloads its songs from YouTube Music, matched by ISRC or by title, artist and length. Doubtful matches wait for you to use, swap or skip them, and a progress page follows the downloads. Songs with a copy are marked on playlist pages and play from the file, offline too (Settings → Prefer downloaded copies).
- **CrossMix:** `Boombrick-CrossMix.zip` installs Boombrick in CrossMix's Apps, with its data in the app's folder. It keeps the Brick awake while it's open, powers off when Power is held, and updates itself from Settings.
- The status bar names the Bluetooth headphones or speaker connected.
- Offline, the Spotify and YouTube tabs say so, with a button that opens Downloads.
- Betas: a version with a suffix is published as a pre-release, which only testers install; Settings offers full releases only.
- `THIRD-PARTY.txt` in both zips holds the third-party licences in full, next to NOTICE.

### Changed

- The status bar shows only the Wi-Fi-off icon when offline, not the word "Offline" as well.

### Fixed

- YouTube Music thumbnails missed while offline show a few seconds after the Wi-Fi is back, not half a minute later.
- A song played right after it was removed from the downloads starts downloading first, instead of after the songs already downloading.
- The download queue's list is saved again by itself when saving it failed, as on a busy card.

## [v0.2.0-beta.1]

A beta for testers: Settings doesn't offer it, and it is installed by hand.

### Added

- **CrossMix:** `Boombrick-CrossMix.zip` installs Boombrick in CrossMix's Apps, with its data in the app's folder. It keeps the Brick awake while it's open, powers off when Power is held, and updates itself from Settings.
- Betas: a version with a suffix, like this one, is published as a pre-release, which only testers install. Every version is offered the next full release.

## [v0.1.1]

### Added

- With the screen off, L1 and R1 skip back and on, and A plays or pauses.

### Fixed

- Power turns the screen back on: the Brick's backlight is woken as NextUI wakes it.

## [v0.1.0]

First release.

### Added

- **Playback:** MP3, FLAC, Opus and M4A; gapless; ReplayGain levelling; seeking; queue with shuffle and repeat, resumed after a restart.
- **Library:** Home, Albums, Artists and Songs, album and artist pages, Queue and Now Playing.
- **Album art** from tags, folder pictures and the Cover Art Archive, with colours taken from it.
- **Synced lyrics** from tags, `.lrc` files and LRCLIB.
- **YouTube Music:** search and browse; downloads saved as tagged Opus files with art and lyrics; a Downloads tab; songs that play when their download lands.
- **Quick menu** (Menu): sleep timer, screen off, Settings and Quit.
- **Settings:** download quality, storage and cache clearing, sleep timer, volume levelling.
- **Screen off:** Power turns the screen off and on, and holding it powers the Brick off.
- **Updates:** the downloader and Boombrick update from Settings, from GitHub releases.
- **Perf mode:** an empty `perf` file in the pak folder logs memory, CPU and frame times.
