# EchoLocal

**Custom Home Assistant firmware for Echo Shows and Dots. No Alexa.**

<a href="https://github.com/ygelfand/echolocal/stargazers"><img src="https://img.shields.io/github/stars/ygelfand/echolocal?style=for-the-badge&label=Stars&color=d6a102" alt="Stars"></a>
<a href="https://github.com/ygelfand/echolocal/releases"><img src="https://img.shields.io/github/downloads/ygelfand/echolocal/total?style=for-the-badge&label=Downloads&color=e8604c" alt="Downloads"></a>
<a href="https://github.com/ygelfand/echolocal/releases/latest"><img src="https://shields.io/github/v/release/ygelfand/echolocal?style=for-the-badge&color=5da3a6" alt="Version"></a>
<a href="https://github.com/ygelfand/echolocal/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/ygelfand/echolocal/ci.yml?style=for-the-badge&label=Build&color=3fbf5f" alt="Build"></a>
<a href="https://buymeacoffee.com/ygelfand"><img src="https://img.shields.io/badge/Buy_me_a_coffee-ffdd00?style=for-the-badge&logo=buymeacoffee&logoColor=000" alt="Buy me a coffee"></a>
<a href="https://discord.gg/efWnv89pg2"><img src="https://img.shields.io/discord/1558296703294115912?style=for-the-badge&logo=discord&logoColor=fff&label=Discord&color=5865f2" alt="Join the community on Discord"></a>
<a href="https://www.echolocal.link"><img src="https://img.shields.io/badge/Docs-www.echolocal.link-ff8a2a?style=for-the-badge" alt="Documentation"></a>

<p align="center">
  <img src="assets/readme/family.jpg" alt="Echo, Lenovo and JBL devices on a desk, all running EchoLocal or LANovo" width="830">
</p>

## Runs on

| Device                   | Codename | OS          | Status       |
| ------------------------ | -------- | ----------- | ------------ |
| Echo Show 8 (2nd gen)    | athena   | Fire OS 7.x | Supported    |
| Echo Show 8 (1st gen)    | crown    | Fire OS 6.x | Supported    |
| Echo Show 5 (2nd gen)    | cronos   | Fire OS 6.x | Supported    |
| Echo Show 5 (1st gen)    | checkers | Fire OS 6.x | Supported    |
| Echo Dot (2nd gen)       | biscuit  | Fire OS 6.x | Supported    |
| Echo Dot (3rd gen, 2018) | donut    | Fire OS 6.x | Experimental |
| Echo (2nd gen)           | radar    | Fire OS 6.x | Experimental |

Have a Lenovo Smart Display? See [LANovo](https://github.com/ygelfand/LANovo). The two work together.

**[Install it](#installing)** · [Gallery](https://www.echolocal.link/use/gallery/) · [Documentation](https://www.echolocal.link)

## Every Echo

- **Talk to it.** Say a wake word and your own Assist pipeline answers. Run two assistants with
  different wake words, and let it recognize who is speaking.
- **Play music** from Music Assistant, cast YouTube Music from your phone, or send the sound to a
  Bluetooth speaker.
- **Call another room**, or broadcast to the whole house.
- **Timers, alarms** and a sound machine for the night.
- **A Bluetooth proxy** for Home Assistant.
- **Every setting in a browser.**

## Echo Dot

Your light ring is a Home Assistant light, with effects that can move to the sound in the room. The
buttons trigger automations: press, hold, double tap or triple tap.

## Echo Show

### Watch

YouTube, Twitch, Plex, Jellyfin, Stremio and IPTV run on the Show itself. You can also cast to it
from your phone, mirror an iPhone, iPad or Mac, or send what's playing to a TV.

<p align="center">
  <img src="assets/readme/video.webp" alt="Big Buck Bunny playing full screen" width="400">
  <img src="docs/src/assets/screens/app-youtube.webp" alt="The YouTube app" width="400">
</p>

### Listen

Browse Music Assistant, group speakers, tune in to internet radio, or use the Show as a Bluetooth
speaker.

<p align="center">
  <img src="docs/src/assets/screens/app-media-demo.webp" alt="The player with cover art and the queue" width="720">
</p>

### Run the house

Lights, cameras, doorbells with two-way audio, thermostats and the alarm panel, all from Home
Assistant. Put your own Home Assistant dashboard on the screen, or use a built-in one:
[Native, Tessera or Rings](https://www.echolocal.link/use/dashboards/).

<p align="center">
  <img src="assets/readme/ha-dashboard.webp" alt="A Home Assistant dashboard on the screen, with lights, climate, doors, the alarm, weather, music and a vacuum" width="720">
</p>

### Call another room

Video calls between any two displays, Echo or Lenovo, over your own network. A Smart Clock has no
camera, so it only shows the other side. Echo Dots are audio only. You can also broadcast to every
room at once.

<p align="center">
  <img src="docs/src/assets/screens/intercom-rooms.webp" alt="The Intercom page, with a card for each room and buttons to call it with audio or video" width="720">
</p>

### Visuals

33 of them, reacting while it listens, answers or plays music:

<p align="center">
  <a href="https://www.echolocal.link/use/visuals/"><img src="assets/readme/paint-splash.webp" alt="The Paint Splash visual" width="265"></a>
  <a href="https://www.echolocal.link/use/visuals/"><img src="assets/readme/fireworks.webp" alt="The Fireworks visual" width="265"></a>
  <a href="https://www.echolocal.link/use/visuals/"><img src="assets/readme/ribbons.webp" alt="The Ribbons visual" width="265"></a>
</p>

### And a lot more

- A family calendar, shopping list, weather radar, and recipes from Mealie
- Your photos from Immich or Google Photos
- 21 clock faces, nine styles and eighteen color themes
- The Show's camera in Home Assistant, Frigate or Blue Iris

New features land all the time. See the
[latest release](https://github.com/ygelfand/echolocal/releases/latest).

## The optional integration

Most of this works with stock Home Assistant. Voice match, the Music app, live video from Home
Assistant cameras, and calls by voice or from a dashboard need the integration.

The
[EchoLocal integration](https://github.com/ygelfand/echolocal-ha) (HACS) adds a dashboard and
cards for these devices, Fleet to compare settings across devices and copy them from one to the
others, calls to an Echo Show from a dashboard, turn history with recordings, a wake word library,
custom tones, groups and a health view. It works with
[LANovo](https://github.com/ygelfand/LANovo) displays too, side by side on the same dashboard. See
[The EchoLocal integration](https://www.echolocal.link/start/integration/).

![The EchoLocal dashboard with Echo Dots and Echo Shows](docs/images/dashboard.png)

## Installing

You need the device connected over USB with TWRP as its recovery. Follow the XDA guide for yours:

- [Echo Dot (2nd gen)](https://xdaforums.com/t/unlock-root-twrp-unbrick-amazon-echo-dot-2nd-gen-2016-biscuit.4761416/), on Fire OS 6
- [Echo Dot (3rd gen)](https://xdaforums.com/t/unlock-root-twrp-unbrick-amazon-echo-dot-3rd-gen-2018-donut.4801400/), on Fire OS 6. It has no USB port: the USB lines are on test pads inside
- [Echo (2nd gen)](https://xdaforums.com/t/unlock-root-twrp-unbrick-amazon-echo-2nd-gen-2017-radar.4801290/), on Fire OS 6
- [Echo Show 5 (1st gen)](https://xdaforums.com/t/unlock-root-twrp-unbrick-amazon-echo-show-5-1st-gen-2019-checkers.4762900)
- [Echo Show 5 (2nd gen)](https://xdaforums.com/t/unlock-root-twrp-unbrick-amazon-echo-show-5-2nd-gen-2021-cronos.4772596)
- [Echo Show 8 (1st gen)](https://xdaforums.com/t/unlock-root-twrp-unbrick-amazon-echo-show-8-1st-gen-2019-crown.4766687)
- [Echo Show 8 (2nd gen)](https://xdaforums.com/t/unlock-root-twrp-unbrick-amazon-echo-show-8-2nd-gen-2021-athena.4804958/)

Download `echolocal` for your computer from the
[latest release](https://github.com/ygelfand/echolocal/releases/latest):

| Computer            | File                           |
| ------------------- | ------------------------------ |
| Mac (Apple silicon) | `echolocal_darwin_arm64`       |
| Mac (Intel)         | `echolocal_darwin_x86_64`      |
| Linux (x86-64)      | `echolocal_linux_x86_64`       |
| Linux (ARM64)       | `echolocal_linux_arm64`        |
| Windows (x86-64)    | `echolocal_windows_x86_64.exe` |
| Windows (ARM64)     | `echolocal_windows_arm64.exe`  |

On macOS and Linux:

```sh
mv echolocal_darwin_arm64 echolocal
chmod +x echolocal
xattr -d com.apple.quarantine echolocal   # macOS only, if Gatekeeper blocks it
./echolocal install --name living-room
```

On Windows:

```powershell
Rename-Item echolocal_windows_x86_64.exe echolocal.exe
.\echolocal.exe install --name living-room
```

The installer detects the device, flashes its boot image, installs EchoLocal, and asks for your
Wi‑Fi if the device isn't on a network yet.

[Watch an install](docs/images/install.gif)

It then shows up in Home Assistant. Add it, and Home Assistant sets its encryption key.

<p align="center">
  <img src="docs/images/echolocal_discovery.png" alt="Home Assistant discovering the device as an ESPHome node" height="230">
  <img src="docs/images/echolocal_discovery_add.png" alt="The confirmation dialog for adding the discovered device" height="230">
</p>

The full guide, with every setting and where to find it, is at
[www.echolocal.link](https://www.echolocal.link).

## Building it yourself

```sh
make build-echod                  # echod for the Echo Dot (2nd gen) and Echo (2nd gen)
make build-echod BOARD=donut      # echod for the Echo Dot (3rd gen)
make build-echod BOARD=crown      # echod for an Echo Show: checkers, cronos, crown or athena
make install-echod                # build, install and restart it on the attached device (requires prior full installation)
```

## How it fits together

- **echod** runs on the device: the hardware, the screen, the wake word engines, the conversation,
  and an ESPHome native API server.
- **echolocal** is the host CLI: installing, Wi‑Fi, and offline tools for debugging the device.
