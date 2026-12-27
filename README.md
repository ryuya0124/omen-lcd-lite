# omen-lcd-lite

HP OMENデスクトップのLCD（USB HID `03F0:7397`、`LCD-PUMP`）に、CPU/GPUの温度や使用率を表示するWindows用ツールです。HPの `OMENLCDDisplayHelper.exe` の代わりに使います。

- 本体はGo製の1ファイル。画像はメモリ上で作り、USBへ直接送ります。画像ファイルは作りません。
- HPのDLL、ヘルパー、MSI Afterburnerは不要です。
- テンプレート15種類と配色5種類。更新は10分に1回から毎秒60回まで。設定画面はWinUI 3です。
- HPのヘルパーが動いている間は送信を止めて待ちます。

![設定画面](docs/settings.png)

調査の経緯、プロトコル、実測値、未解決の点は [docs/HANDOFF.md](docs/HANDOFF.md) にあります。

## ビルド

Go 1.27以降と、設定画面には .NET 11 SDK が必要です。

```powershell
go vet ./...; go test ./...
go build -trimpath -ldflags "-s -w -H=windowsgui" -o omen-lcd-lite.exe .
dotnet build ui\OmenLcdLite.Settings.csproj -c Release -p:UseSharedCompilation=false
```

テストは実機に触れません。

## ログオン時に自動で起動する

```powershell
.\scripts\Install.ps1     # UAC承認が1回出る
.\scripts\Uninstall.ps1   # 元に戻す（設定ファイルは残す）
```

`C:\Program Files\omen-lcd-lite` に入れ、タスク `OMEN LCD Lite` を登録します。ログオンの20秒後に管理者権限で起動します。更新するときも `Install.ps1` を実行します。

## 使い方

設定画面は `OmenLcdLite.Settings.exe`（インストール後はスタートメニューの「OMEN LCD Lite」）です。変更はその場で保存され、LCDにも反映されます。閉じても表示は続きます。

| コマンド | 内容 |
|---|---|
| `run`（既定） | 表示を続ける |
| `once` | 1枚だけ送る |
| `detect` | LCD、HPヘルパー、センサーの検出結果。LCDには送らない |
| `templates` / `colors` | テンプレート / 配色の一覧（JSON） |
| `render --demo --out <ファイルまたはフォルダー>` | 画像を作るだけ |
| `reload` / `stop` | 設定の読み直し / 停止 |

設定は `%APPDATA%\omen-lcd-lite\config.json` に、オプション名をキーとして書きます。コマンドラインが優先です。

| オプション | 既定値 | 内容 |
|---|---|---|
| `template` | `dual` | 表示の種類 |
| `colors` | `ember` | 配色。`ember`、`aurora`、`omen`、`gold`、`mono` |
| `background` | なし | `image` テンプレートの背景（PNG/JPEG、8192ピクセルまで）。読めないときは標準の背景 |
| `fps` | `0` | 毎秒の更新回数（5〜60）。`0` は `interval` を使う |
| `interval` | `10s` | 更新間隔（1秒〜10分） |
| `sensor-interval` | `1s` | センサーを読む最短間隔 |
| `load-step` | `5` | 使用率を丸める単位（%） |
| `refresh` | `1m` | 絵が同じでも送り直す間隔。`0` は送り直さない |
| `quality` | `80` | JPEG品質 |
| `on-helper` | `wait` | HPヘルパーが動いているときの動作（下記） |
| `helper-check` / `helper-quiet` | `5s` / `4s` | ヘルパーの確認間隔 / 休止とみなす時間 |
| `helper-exe` | `OMENLCDDisplayHelper.exe` | 避けるプログラム（カンマ区切り） |
| `device` | `auto` | `03f0:7397` の形式 |
| `cpu-temp-url` | なし | CPU温度をJSONで返す、このPC上のプログラムのURL（下記） |
| `cpu-temp-key` | `cpuTemperature` | そのJSONの最上位のキー |
| `afterburner` | `true` | 取れない値だけ、起動中のMSI Afterburnerから補う |
| `gpu` | `auto` | Afterburnerから補うときのGPU名 |
| `cpus` | `auto` | 使うCPU。`auto` は最後の物理コア |
| `packet-gap` | `auto` | USBパケットの間隔（0〜50ms） |
| `audio-state` / `audio-limit` | なし / `1` | LineInputLowLatencyの `state.json` を見て、音の異常がこの数だけ増えたら停止 |
| `max-time` | `0` | 自動終了までの時間 |
| `status-file` | `%LOCALAPPDATA%\omen-lcd-lite\status.txt` | 状態が変わったときだけ書く |
| `every-frame` / `trace` | なし | 負荷試験用 |

管理者として動くときは、設定ファイルの `status-file`、`trace`、`out`、`helper-exe` をエラーにします。設定ファイルは一般権限で書き換えられるためです。

終了コード: `0` 正常、`1` 一般エラー、`2` 引数、`3` 起動済み、`4` HPヘルパー動作中、`8` LCDの通信、`10` 音の異常。

## HPヘルパーとの競合回避

プロセスの有無ではなく、`helper-check` ごとにCPUを使ったかどうかで判定します。一時停止中のヘルパーは競合とみなしません。

| `on-helper` | ヘルパーが動いているとき |
|---|---|
| `wait` | 送信をやめてLCDを閉じ、`helper-quiet` の間止まっていたら再開する |
| `suspend` | ヘルパーを一時停止して表示する。終了時に、自分で止めたものだけ元に戻す |
| `exit` | 終了コード4で終わる |
| `force` | 確認せずに送る。画面を取り合う |

Windows 11では、`suspend` 中に本ツールが強制終了されてもヘルパーは自動で動き出します。それより前のWindowsでは止まったままになり、サインアウトで元に戻ります。

一時停止したヘルパーをほかのプログラムが再開した場合は、止め直さずに `wait` と同じ動作になります。

## CPU温度

Windows標準の方法では取得できませんでした。次の順に探し、どちらもなければ使用率を表示します。

1. `cpu-temp-url`: 常駐の監視プログラムが返すJSON。例: `http://127.0.0.1:9124/metrics`。10秒ごとに読みます。指定できるのは `127.0.0.1` などのループバックアドレスだけです。
2. 起動中のMSI Afterburner。

80℃以上は黄、90℃以上は赤で表示します。

## 安全のための設計

- 送るのは「保存せずに1枚表示する」命令だけです。本体への保存、ファームウェア更新、ポンプ制御は実装していません。
- 送信が3回続けて失敗するか、LCDが見つからないときは送信をやめます。15秒後から最長5分まで間隔を延ばして試し、約1時間つながらなければ終了します。その間、状態ファイルは状態が変わったときしか書きません。
- 動作中に設定を読み直して誤りがあれば、前の設定のまま続けます。起動できなかった理由は `status.txt` に残ります。

HPとは無関係の非公式ツールです。自己責任で使ってください。
