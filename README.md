# clipsave

`clipsave.exe` sends **Win+Alt+G** once to ask Xbox Game Bar to save recent
gameplay. Enable **Settings → Gaming → Captures → Record what happened**
before playing and keep the game focused when triggering the app.

Build from the project directory on Windows:

```powershell
go build -ldflags="-H=windowsgui" -o clipsave.exe .
```

The executable opens no console window. To test from PowerShell, run the
following and switch back to the game within three seconds:

```powershell
Start-Sleep -Seconds 3; .\clipsave.exe
```
