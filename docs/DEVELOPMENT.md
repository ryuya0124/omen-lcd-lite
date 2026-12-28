# 開発者向けの説明

利用者向けの説明は [README](../README.md)、調査の経緯・プロトコル・実測値は [HANDOFF](HANDOFF.md) にあります。

## 構成

- 本体とテストは `cmd/omen-lcd-lite/`。Goで1つの実行ファイルにまとめ、メモリ上で作った画像をUSBへ直接送る。
- 音声の監視は `cmd/audiowatch/`、アイコンの生成は `cmd/icon/`。
- 設定画面はWinUI 3（`ui/`）。本体をコマンドで呼び、設定は `config.json` に書く。
- セットアップはInno Setup 6（`installer/`）。
- HPのDLL、画像、フォント、ロゴは含まない。

## ビルド

Go 1.27.5以降、設定画面には .NET 11 SDK、セットアップの作成には Inno Setup 6 が必要です。Windowsでリポジトリのルートから実行します。

```powershell
go vet ./...; go test ./...
go build -trimpath -ldflags "-s -w -H=windowsgui" -o omen-lcd-lite.exe ./cmd/omen-lcd-lite
go run ./cmd/icon   # アイコンを描き直すときだけ
dotnet build ui\OmenLcdLite.Settings.csproj -c Release -p:UseSharedCompilation=false
.\scripts\Build-Installer.ps1 -Version 1.0.0
```

アイコンは `cmd/icon` が描き、`ui/app.ico`、`installer/wizard.bmp`、`docs/icon.png` に書きます。本体に入れる `cmd/omen-lcd-lite/rsrc_windows_amd64.syso` は、`go run github.com/akavel/rsrc@v0.10.2 -ico ui/app.ico -arch amd64 -o cmd/omen-lcd-lite/rsrc_windows_amd64.syso` で作り直します。

テストは実機に触れません。`v1.0.0` のようなタグをpushすると、GitHub Actionsがセットアップを作り、まっさらなWindowsでインストール、更新、アンインストールを試してから公開します。

## コマンド

| コマンド | 内容 |
|---|---|
| `run`（既定） | 表示を続ける |
| `once` | 1枚だけ送る |
| `check` | 対応するLCDがあれば終了コード0、なければ8 |
| `detect` | LCD、HPヘルパー、センサーの検出結果。LCDには送らない |
| `templates` / `colors` / `fonts` / `cores` | テンプレート / 配色 / フォント / CPUコアの一覧（JSON） |
| `render --demo --out <ファイルまたはフォルダー>` | 画像を作るだけ |
| `reload` / `stop` | 設定の読み直し / 停止 |

終了コード: `0` 正常、`1` 一般エラー、`2` 引数、`3` 起動済み、`4` HPヘルパー動作中、`8` LCDの通信、`10` 音の異常。

### セットアップのコマンド

```powershell
.\omen-lcd-lite-setup-1.0.0.exe /VERYSILENT /HELPER=suspend      # 純正を一時停止して表示
.\omen-lcd-lite-setup-1.0.0.exe /VERYSILENT /TASKS=""            # 自動起動なし
& "$env:ProgramFiles\omen-lcd-lite\unins000.exe" /VERYSILENT     # 設定は残す
```

## 設定ファイル

`%APPDATA%\omen-lcd-lite\config.json` に、オプション名をキーとして書きます。優先順は、コマンドライン、このファイル、インストール時の選択（プログラムと同じ場所の `defaults.json`）です。

| オプション | 既定値 | 内容 |
|---|---|---|
| `template` | `dual` | 表示の種類 |
| `variant` | `1` | 色違いのあるテンプレート（「純正風」、`terminal`、`sonar`）の色（1から） |
| `colors` | `ember` | 配色。`ember`、`aurora`、`omen`、`gold`、`mono` |
| `font` | `auto` | テンプレート標準の字体。`fonts` のIDか、フォントファイルのパスを指定すると全テンプレートの文字に適用 |
| `background` | なし | 「画像」のテンプレートの背景（PNG/JPEG、8192ピクセルまで）。読めないときは標準の背景 |
| `fps` | `30` | 毎秒の更新回数（5〜60）。`0` は `interval` を使う |
| `interval` | `10s` | 更新間隔（1秒〜10分）。`fps` を書かずにこれだけ書いた場合も有効 |
| `fade` | `400ms` | 数字が次の値へ切り替わる時間（0〜1秒）。`0` はすぐに変える |
| `idle-off` | `5m` | PCを使わないときLCDを消すまでの時間（10秒〜24時間）。`0` は消さない |
| `sensor-interval` | `1s` | センサーを読む最短間隔 |
| `load-step` | `5` | 使用率を丸める単位（%） |
| `refresh` | `1m` | 絵が同じでも送り直す間隔。`0` は送り直さない |
| `quality` | `80` | JPEG品質 |
| `backdrop` | `color` | 暗い部分。`color` は深い色を敷いて液晶の黒浮きを隠す。`black` は黒のまま。画像のテンプレートには使わない |
| `brightness` | `80` | 画面の明るさ（10〜100%）。接続時と約1分ごとに送る |
| `on-helper` | `wait` | HPヘルパーが動いているときの動作（下記） |
| `helper-check` / `helper-quiet` | `5s` / `4s` | ヘルパーの確認間隔 / 休止とみなす時間 |
| `helper-exe` | `OMENLCDDisplayHelper.exe` | 避けるプログラム（カンマ区切り） |
| `device` | `auto` | `auto` は実機で確認した `03f0:7397` だけ。同じプロトコルの `0416:7397`（未確認）は明示した場合だけ使う。ほかの機器は指定できない |
| `cpu-temp-url` | なし | CPU温度をJSONで返す、このPC上のプログラムのURL |
| `cpu-temp-key` | `cpuTemperature` | そのJSONの最上位のキー |
| `afterburner` | `true` | 取れない値だけ、起動中のMSI Afterburnerから補う |
| `gpu` | `auto` | Afterburnerから補うときのGPU名 |
| `cpus` | `auto` | 使うCPU。`auto` は、音の処理が優先するコアを除いた最後の物理コア。約1分ごとに見直す。`all`、または `0x3000` のようなマスク |
| `audio-programs` | `AudioEngine.exe,LineInputLowLatency.exe,audiodg.exe` | `auto` が避ける音のプログラム（カンマ区切り）。読むだけで変更しない |
| `packet-gap` | `auto` | USBパケットの間隔（0〜50ms） |
| `audio-state` / `audio-limit` | なし / `1` | LineInputLowLatencyの `state.json` を見て、音の異常がこの数だけ増えたら停止 |
| `max-time` | `0` | 自動終了までの時間 |
| `status-file` | `%LOCALAPPDATA%\omen-lcd-lite\status.txt` | 状態が変わったときだけ書く |
| `every-frame` / `trace` | なし | 負荷試験用 |

管理者として動くときは、設定ファイルの `status-file`、`trace`、`out`、`helper-exe` をエラーにします。設定ファイルは一般権限で書き換えられるためです。

### フォント

`omen-lcd-lite.exe fonts` は `id`、`name`、`kind`（`auto` / `preset` / `custom`）を含むJSON配列を返します。追加フォントには `path` も付きます。`square` と `gofont` は内蔵です。`segoe`、`bahnschrift`、`consolas`、`impact`、`georgia`、`comic`、`yugothic`、`meiryo` はWindowsに入っているものだけが候補になります。

`%APPDATA%\omen-lcd-lite\fonts` と本体の隣の `fonts` をこの順で探します。同じファイル名ならユーザー側を優先します。TTF、OTF、TTC は1ファイル32 MiBまでで、TTC は先頭の書体を使います。例えば `{"font":"custom:MyFont.ttf"}` を保存して `reload` するか、次のようにプレビューできます。

```powershell
.\omen-lcd-lite.exe render --demo --font custom:MyFont.ttf --out preview.jpg
```

選んだフォントを読めないときは `auto` に戻り、特定の文字だけ足りないときはその文字を標準のフォントで補います。

## HPヘルパーとの競合回避

プロセスの有無ではなく、`helper-check` ごとにCPUを使ったかどうかで判定します。一時停止中のヘルパーは競合とみなしません。

| `on-helper` | ヘルパーが動いているとき |
|---|---|
| `wait` | 送信をやめてLCDを閉じ、`helper-quiet` の間止まっていたら再開する |
| `suspend` | ヘルパーを一時停止して表示する。終了時に、自分で止めたものだけ元に戻す |
| `exit` | 終了コード4で終わる |
| `force` | 確認せずに送る。画面を取り合う |

Windows 11では、`suspend` 中に本ツールが強制終了されてもヘルパーは自動で動き出します。それより前のWindowsでは止まったままになり、サインアウトで元に戻ります。一時停止したヘルパーをほかのプログラムが再開した場合は、止め直さずに `wait` と同じ動作になります。

## テンプレートの追加

[HANDOFF の11章](HANDOFF.md) を見てください。以下はすべて `cmd/omen-lcd-lite/` 内のファイルです。「イカつい計器」は `draw_gear.go` と `draw_gear2.go`、針と塗りつぶしの共通部品は `draw_gauge.go`、「車のメーター」は `draw_car.go`、「純正風」は `draw_omen.go`、その字体は `square.go`（線で描く自前の字体）です。HPのロゴ、画像、フォントは入れないでください。

## 安全のための設計

- 最初にLCDを探します。機器の一覧を見るだけで、20秒待っても見つからなければ終了コード8で終わります。機種ID、表示用の区画、データ長がすべて合う機器にだけ送ります。
- 送るのは「保存せずに1枚表示する」命令と「画面の明るさ」の命令だけです。本体への保存、ファームウェア更新、ポンプ制御は実装していません。
- 送信が3回続けて失敗するか、LCDが見つからないときは送信をやめます。15秒後から最長5分まで間隔を延ばして試し、約1時間つながらなければ終了します。その間、状態ファイルは状態が変わったときしか書きません。
- 動作中に設定を読み直して誤りがあれば、前の設定のまま続けます。起動できなかった理由は `status.txt` に残ります。
