# 🎵 Geniemusic

> A high-performance Discord music bot built with Go, DiscordGo, and Lavalink.

**Geniemusic** is a Discord music bot designed to provide a reliable and responsive music experience inside Discord voice channels.

The project is built with **Go** and integrates with **Lavalink** for audio playback, while **DiscordGo** handles Discord Gateway and API communication.

The project is also designed with a modular architecture so that commands, event handlers, queue management, and Lavalink events can be maintained independently.

---

## ✨ Features

* 🎵 Music playback through Lavalink
* 🔊 Voice channel integration
* 📋 Per-guild music queues
* ⏯️ Play / Pause / Resume
* ⏭️ Skip tracks
* 🔁 Loop playback
* 🔀 Queue shuffle
* 🧹 Clear queue
* 📜 Queue inspection
* 🎚️ Volume control
* 🎶 Now Playing information
* 📊 Playback progress updates
* 🔌 Lavalink event handling
* ⚙️ Environment-based configuration
* 🐳 Docker support
* 📝 Structured application logging
* 🛑 Graceful shutdown handling

---

## 🛠️ Tech Stack

| Technology                                            | Purpose                              |
| ----------------------------------------------------- | ------------------------------------ |
| [Go](https://go.dev/)                                 | Application runtime and core backend |
| [DiscordGo](https://github.com/bwmarrin/discordgo)    | Discord API and Gateway integration  |
| [DisGoLink](https://github.com/disgoorg/disgolink)    | Lavalink client                      |
| [Lavalink](https://github.com/lavalink-devs/Lavalink) | Audio streaming and playback         |
| [godotenv](https://github.com/joho/godotenv)          | Environment configuration            |
| Docker                                                | Containerized deployment             |

The current project uses **Go 1.26.3** and dependencies including DiscordGo `v0.29.0` and DisGoLink `v4`.

---

## 🏗️ Architecture

Geniemusic separates responsibilities into several packages:

```text
be-geniemusic/
│
├── buttons/
│   └── Discord button interactions
│
├── commands/
│   ├── clearqueue.go
│   ├── loop.go
│   ├── nowplaying.go
│   ├── pause.go
│   ├── play.go
│   ├── queue.go
│   ├── queuetype.go
│   ├── resume.go
│   ├── shuffle.go
│   ├── skip.go
│   ├── stop.go
│   └── volume.go
│
├── handlers/
│   └── voice_handlers.go
│
├── lavalinkhandler/
│   └── Lavalink event handling
│
├── models/
│   └── application state and data models
│
├── updater/
│   └── update-related functionality
│
├── utils/
│   └── logging and utility functions
│
├── Dockerfile
├── go.mod
├── go.sum
└── main.go
```

The application initializes the Discord session, configures Discord intents, creates the bot state, registers voice and Lavalink handlers, and starts the music system.

---

## 🎮 Commands

The bot currently provides commands for managing music playback and queues.

| Command      | Description                         |
| ------------ | ----------------------------------- |
| `play`       | Play or add a track to the queue    |
| `pause`      | Pause the current track             |
| `resume`     | Resume playback                     |
| `skip`       | Skip the current track              |
| `stop`       | Stop playback                       |
| `queue`      | Display the current queue           |
| `clearqueue` | Clear the current queue             |
| `shuffle`    | Shuffle the queue                   |
| `loop`       | Configure loop playback             |
| `volume`     | Adjust playback volume              |
| `nowplaying` | Display the currently playing track |

> Command names and invocation syntax may depend on the current Discord command registration implemented in the project.

---

## 🔊 Lavalink

Geniemusic uses Lavalink as the audio processing layer.

Instead of processing audio directly inside the Discord bot, the application communicates with a Lavalink node and delegates audio playback to it.

```text
Discord
   │
   │ Discord Gateway / API
   ▼
┌───────────────────┐
│    Geniemusic     │
│      Go Bot       │
└─────────┬─────────┘
          │
          │ DisGoLink
          ▼
┌───────────────────┐
│     Lavalink      │
│      Node         │
└─────────┬─────────┘
          │
          ▼
     Audio Stream
          │
          ▼
   Discord Voice
```

This architecture allows the Discord bot and audio processing layer to remain separated.

---

## ⚙️ Configuration

Create a `.env` file in the project root.

```env
TOKEN=your_discord_bot_token

NODE_NAME=your_lavalink_node
NODE_ADDRESS=localhost:2333
NODE_PASSWORD=your_lavalink_password
NODE_SECURE=false

LOG_LEVEL=info
```

### Environment Variables

| Variable        | Required | Description                       |
| --------------- | -------- | --------------------------------- |
| `TOKEN`         | ✅        | Discord bot token                 |
| `NODE_NAME`     | ✅        | Lavalink node name                |
| `NODE_ADDRESS`  | ✅        | Lavalink node address             |
| `NODE_PASSWORD` | ✅        | Lavalink authentication password  |
| `NODE_SECURE`   | ❌        | Enable secure Lavalink connection |
| `LOG_LEVEL`     | ❌        | Logging level                     |

Supported logging levels include:

```text
debug
info
warn
error
```

The application defaults to `info` when no valid logging level is provided.

---

## 🚀 Getting Started

### 1. Clone the repository

```bash
git clone https://github.com/mvrjago/be-geniemusic.git
cd be-geniemusic
```

### 2. Install dependencies

```bash
go mod download
```

### 3. Configure environment variables

Create your `.env` file:

```bash
cp .env.example .env
```

Then configure your Discord and Lavalink credentials.

> If `.env.example` is not included in your current repository, create it manually based on the configuration section above.

### 4. Start Lavalink

Geniemusic requires a running Lavalink server.

Configure the Lavalink node so that it matches:

```env
NODE_ADDRESS=localhost:2333
NODE_PASSWORD=your_lavalink_password
NODE_SECURE=false
```

### 5. Run the bot

```bash
go run .
```

Or build the binary:

```bash
go build -o geniemusic .
```

Then run:

```bash
./geniemusic
```

---

## 🐳 Docker

Geniemusic includes a `Dockerfile` for containerized deployment.

Build the image:

```bash
docker build -t geniemusic .
```

Run the container:

```bash
docker run -d \
  --name geniemusic \
  --restart unless-stopped \
  --env-file .env \
  geniemusic
```

Make sure the Lavalink node is reachable from inside the container.

For example, if Lavalink is running in another Docker container, use the Docker network/container hostname rather than `localhost`.

---

## 🔐 Discord Bot Setup

To run Geniemusic, create a bot application through the Discord Developer Portal.

The bot requires access to Discord Gateway events related to:

* Guilds
* Voice states

The application configures these intents during startup.

After creating the bot, add it to your Discord server with the appropriate permissions required for:

* View Channels
* Send Messages
* Embed Links
* Connect
* Speak

Avoid committing your Discord token or Lavalink password to Git.

---

## 📦 Development

Format the source code:

```bash
go fmt ./...
```

Run static checks:

```bash
go vet ./...
```

Build the project:

```bash
go build ./...
```

Run the application:

```bash
go run .
```

---

## 🧪 Testing

Run the Go test suite:

```bash
go test ./...
```

For verbose output:

```bash
go test -v ./...
```

---

## 📈 Project Goals

Geniemusic is primarily built as a personal engineering project and portfolio project focused on demonstrating practical backend development with Go.

The project explores several real-world engineering concepts:

* Event-driven architecture
* Discord Gateway integration
* Voice state management
* Asynchronous music playback
* Queue management
* External service integration
* Lavalink communication
* Environment-based configuration
* Graceful shutdown
* Containerized deployment
* Structured logging

---

## 🧠 Engineering Highlights

### Modular Command System

Music commands are separated into individual Go files, making the command layer easier to maintain and extend.

### Per-Guild Queue Management

The bot maintains independent queue state for different Discord servers, allowing multiple guilds to use the music system independently.

### Lavalink Event Handling

Playback-related events are handled separately from Discord interaction logic.

This keeps Discord event handling and audio event processing decoupled.

### Graceful Shutdown

The application listens for operating-system termination signals and performs a controlled shutdown instead of terminating abruptly.

### Environment-Based Configuration

Sensitive credentials and infrastructure configuration are loaded from environment variables instead of being hardcoded into the source code.

---

## 🔒 Security

Never commit sensitive credentials to the repository.

Do **not** commit:

```text
.env
Discord bot tokens
Lavalink passwords
API keys
private credentials
```

If credentials are accidentally exposed, revoke and regenerate them immediately.

---

## 🗺️ Roadmap

Potential improvements for future versions:

* [ ] Add automated unit tests
* [ ] Add integration tests for Lavalink
* [ ] Improve command error handling
* [ ] Add richer Now Playing UI
* [ ] Add persistent queue support
* [ ] Add playlist support
* [ ] Add Spotify integration
* [ ] Add metrics and monitoring
* [ ] Add health checks
* [ ] Add CI/CD pipeline
* [ ] Improve Docker deployment
* [ ] Add automated releases
* [ ] Add comprehensive API/documentation examples

---

## 📸 Demo

> Add screenshots or GIFs of Geniemusic running inside Discord here.

Example:

```text
Discord Server
      │
      ├── 🎵 Play
      ├── 📋 Queue
      ├── ⏯️ Pause / Resume
      ├── ⏭️ Skip
      └── 🔊 Volume
```

A short demo GIF is recommended for the repository because it immediately demonstrates the project to recruiters, developers, and potential collaborators.

---

## 👨‍💻 Author

**mvrjago**

GitHub: [@mvrjago](https://github.com/mvrjago)

---

## 📄 License

This project is licensed under the **MIT License**.

See the [`LICENSE`](LICENSE) file for the full license text.

---

## ⭐ Portfolio

Geniemusic is part of my personal software engineering portfolio.

The project demonstrates practical experience with:

```text
Go
├── Discord API
├── Event-driven systems
├── Concurrent state management
├── Lavalink
├── Audio streaming architecture
├── Docker
├── Environment configuration
└── Production-oriented logging
```

If you find the project useful or interesting, consider giving it a ⭐ on GitHub.

---

<p align="center">
  Built with ❤️ and Go by <strong>mvrjago</strong>
</p>
