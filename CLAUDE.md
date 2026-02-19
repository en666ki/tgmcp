# mcptg — MCP Server for Telegram (MTProto)

Full-featured Go MCP server providing AI agents (Claude Code, Cursor, etc.) with complete Telegram user account access via MTProto protocol.

## Stack

| Component | Technology |
|-----------|------------|
| Language | Go 1.23+ |
| MCP SDK | `github.com/mark3labs/mcp-go` |
| Telegram MTProto | `github.com/gotd/td` |
| Config | env vars + optional YAML |
| Telegram session | file-based (gotd FileStorage, `~/.mcptg/session.json`) |
| MCP transport | stdio (primary), SSE (optional) |

## Business Requirements

### Target Users
- Developers using AI agents for workflow automation
- Telegram power-users wanting AI assistant for managing conversations

### Functional Groups (by priority)

**P0 — MVP:**
1. Authentication — phone + code + 2FA, session persistence
2. Dialogs — list chats/channels/groups with filtering, unread
3. Messages read — history, unread, search within chat
4. Messages write — send text, reply, forward
5. Messages edit/delete
6. Mark as read

**P1 — Extended:**
7. Contacts — list, search by username
8. Global search — messages across all chats
9. Chat management — create groups, invite, kick, archive
10. Reactions — add/remove
11. Pins — pin/unpin messages

**P2 — Advanced:**
12. Media — download/upload files and photos
13. Profile — update name/bio/photo
14. Drafts — save/read
15. Folders — manage chat folders

### Non-functional
- Security: session stored locally, no data leaks
- Reliability: auto-reconnect, rate limit handling
- Simplicity: single binary, env/file config
- Compatibility: stdio transport (Claude Code), optional SSE

## Technical Requirements

### Authentication Flow
- First launch: interactive flow via stdin (phone -> code -> 2FA)
- Session saved to file (`~/.mcptg/session`)
- Subsequent launches: auto-connect from saved session

### MCP Tools

**Dialogs:**
- `list_dialogs` — list dialogs (filter: type, limit, offset, unread_only)
- `get_dialog` — info about specific dialog

**Messages:**
- `get_messages` — chat message history (chat_id, limit, offset_id)
- `get_unread_messages` — unread messages (chat_id or all)
- `send_message` — send text (chat_id, text, reply_to_msg_id?)
- `edit_message` — edit (chat_id, msg_id, new_text)
- `delete_messages` — delete (chat_id, msg_ids[])
- `forward_messages` — forward (from_chat_id, to_chat_id, msg_ids[])
- `search_messages` — search (chat_id?, query, limit)

**Actions:**
- `mark_as_read` — mark chat as read (chat_id)
- `send_reaction` — react (chat_id, msg_id, emoji)
- `pin_message` — pin (chat_id, msg_id)
- `unpin_message` — unpin (chat_id, msg_id)

**Users & Contacts:**
- `resolve_username` — find user/channel by @username
- `get_contacts` — contact list
- `get_user_info` — user info by id

**Chat Management:**
- `create_group` — create group (title, user_ids[])
- `invite_to_chat` — invite user
- `leave_chat` — leave chat
- `archive_chat` — archive/unarchive

### MCP Resources
- `telegram://me` — current user profile
- `telegram://dialog/{id}` — chat metadata

### Safety Constraints
- Rate limiting: respect Telegram API limits (gotd handles this)
- Dangerous operations (delete, leave_chat) require explicit `confirm: true`
- Max 100 messages per request (prevent accidental full history dump)
- No access to account passwords/secrets via MCP

## Project Structure

```
mcptg/
├── CLAUDE.md
├── go.mod
├── go.sum
├── main.go                  # entrypoint, CLI flags, startup
├── internal/
│   ├── config/
│   │   └── config.go        # configuration loading (env + file)
│   ├── telegram/
│   │   ├── client.go         # telegram client wrapper, auth, session
│   │   ├── dialogs.go        # dialog operations
│   │   ├── messages.go       # message operations
│   │   ├── users.go          # user/contact operations
│   │   ├── chats.go          # chat management operations (P1, not yet)
│   │   └── media.go          # media operations (P2, not yet)
│   ├── mcp/
│   │   ├── server.go         # MCP server setup, tool registration
│   │   ├── helpers.go        # parseIntList and other util
│   │   ├── tools_dialogs.go  # dialog tool handlers
│   │   ├── tools_messages.go # message tool handlers
│   │   ├── tools_actions.go  # mark_as_read, get_unread_messages
│   │   ├── tools_users.go    # user tool handlers
│   │   ├── tools_chats.go    # chat management tool handlers (P1, not yet)
│   │   └── resources.go      # MCP resource handlers
│   └── auth/
│       └── auth.go           # interactive auth flow (stdin)
└── README.md
```

## Conventions
- Keep tool handlers thin: parse params -> call telegram layer -> format response
- Telegram layer (`internal/telegram/`) owns all gotd interaction
- MCP layer (`internal/mcp/`) owns all mcp-go interaction
- Return structured JSON from tools for agent consumption
- Use `slog` for logging
- Errors: wrap with context, never expose raw MTProto errors to agent

## Build & Run

```bash
# Build
go build -o mcptg .

# Authenticate (first time only)
TELEGRAM_APP_ID=... TELEGRAM_APP_HASH=... ./mcptg auth

# Run MCP server (stdio)
TELEGRAM_APP_ID=... TELEGRAM_APP_HASH=... ./mcptg

# Claude Code config (~/.claude/settings.json):
# "mcpServers": {
#   "telegram": {
#     "command": "/path/to/mcptg",
#     "env": { "TELEGRAM_APP_ID": "...", "TELEGRAM_APP_HASH": "..." }
#   }
# }
```

## Current Status (MVP)
Implemented tools: list_dialogs, get_messages, get_unread_messages, send_message, edit_message, delete_messages, forward_messages, search_messages, mark_as_read, resolve_username, get_user_info
Implemented resources: telegram://me
NOT yet implemented: reactions, pins, chat management, media, drafts, folders
