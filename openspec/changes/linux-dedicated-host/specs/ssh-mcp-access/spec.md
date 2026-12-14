# Spec Delta

## Purpose

Gives the user's own computer the full MCP tool set of a bridge running on another host, through an SSH key that can do nothing else there.

## ADDED Requirements

### Requirement: Full MCP server through a forced command
The repository SHALL provide an SSH entry program that, when the client sends no command, serves MCP over stdio on the host with the same tools and markers as a local stdio server. It SHALL write nothing but MCP messages to standard output.

#### Scenario: Containers in use
- **WHEN** the services run in containers
- **THEN** the session runs in its own temporary container, which is removed when the client disconnects, and the running services are not affected

#### Scenario: Claude on the Mac
- **WHEN** an MCP client runs `ssh` to the host with the restricted key
- **THEN** it can list and call every stdio tool, including `send_file`, `download_media` and the listener tools

### Requirement: The key gives no shell
The entry program SHALL accept only starting the MCP server, fetching a media file and uploading a file. It SHALL refuse any other command with a non-zero status, and SHALL never pass client text to a shell for evaluation.

#### Scenario: Arbitrary command
- **WHEN** the client runs `ssh host 'cat /etc/passwd'` with the restricted key
- **THEN** the command is refused and its output is not returned

#### Scenario: Command hidden in a file name
- **WHEN** the client asks to fetch a path that contains `$(id)` or `; id`
- **THEN** the text is treated as a file name and nothing is executed

### Requirement: Fetching downloaded media
The entry program SHALL return the bytes of a file that `download_media` saved in a chat's folder of the store. It SHALL refuse every other path, including the databases and links that lead outside those folders.

#### Scenario: Downloaded image
- **WHEN** the client fetches the path returned by `download_media`
- **THEN** it receives that file's exact bytes

#### Scenario: Session database
- **WHEN** the client tries to fetch `store/whatsapp.db`, directly or through `..` or a symbolic link
- **THEN** the request is refused and no bytes are returned

### Requirement: Uploading files to send
The entry program SHALL store an uploaded file in an outbox folder that the bridge accepts media from, and SHALL print its path on the host. It SHALL accept only a plain file name, refuse hidden names and files over 100 MB, and never overwrite an existing file. Uploads SHALL be removed automatically after seven days.

#### Scenario: Upload and send
- **WHEN** the client uploads `report.pdf` and calls `send_file` with the printed path
- **THEN** the bridge accepts the path, subject to its send guardrails

#### Scenario: Name with a folder
- **WHEN** the client uploads with the name `../store/messages.db`
- **THEN** the upload is refused and no file is written
