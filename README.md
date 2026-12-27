# omen-lcd-lite

HP OMENデスクトップのLCD（USB HID `03F0:7397`、`LCD-PUMP`）に、CPU/GPUの温度や使用率を表示するWindows用ツールです。HPの `OMENLCDDisplayHelper.exe` の代わりに使います。

- 本体はGo製の1ファイル。画像はメモリ上で作り、USBへ直接送ります。画像ファイルは作りません。
- HPのDLL、ヘルパー、MSI Afterburnerは不要です。
- テンプレート79種類（かっこいい、かわいい、情報、時計、シンプル、画像）と配色5種類。うち36種類は動きます。
- 更新は毎秒60回が標準です。10分に1回まで減らせます。数字は桁ごとに滑らかに切り替わります。設定画面はWinUI 3です。
- PCを5分使わないとLCDを消し、触ると戻します。時間は変えられます。
- HPのヘルパーが動いている間は送信を止めて待ちます。
- 対応するLCDがないPCでは、何も送らず、純正のプログラムにも触れずに終了します。セットアップもインストールを中止します。

![設定画面](docs/settings.png)

調査の経緯、プロトコル、実測値、未解決の点は [docs/HANDOFF.md](docs/HANDOFF.md) にあります。

## インストール

[Releases](https://github.com/ryuya0124/omen-lcd-lite/releases) の `omen-lcd-lite-setup-<版>.exe` を実行します。Windows 10 2004以降（x64）で動き、.NETなどを別に入れる必要はありません。

- 署名がないため、SmartScreenの警告が出ることがあります。同じ場所の `SHA256SUMS.txt` でファイルを確認できます。
- UAC承認は1回です。`C:\Program Files\omen-lcd-lite` に入ります。管理者として動くため、場所は変えられません。
- 「ログオン時に自動で表示を始める」を選ぶと、タスク `OMEN LCD Lite` を登録します。インストールした人のログオンから20秒後に、管理者権限で起動します。
- 純正の表示が動いているときの動作を選べます。既定は「待つ」です。
- 更新するときも、新しいセットアップを実行します。設定は引き継ぎます。

### アンインストール

Windowsの「設定」→「アプリ」→「インストールされているアプリ」から削除します。

1. 本ツールを止める
2. タスク、共有データ、ショートカット、プログラムを消す
3. **一時停止したままの純正の表示プログラムを再開する**（手動で止めたものも含む）
4. 設定も消すか尋ねる（既定は残す）

純正のプログラムやその設定は変更しないので、ほかに戻すものはありません。純正が起動していない場合は、次のサインインで起動します。

### コマンドで行う場合

```powershell
.\omen-lcd-lite-setup-1.0.0.exe /VERYSILENT /HELPER=suspend      # 純正を一時停止して表示
.\omen-lcd-lite-setup-1.0.0.exe /VERYSILENT /TASKS=""            # 自動起動なし
& "$env:ProgramFiles\omen-lcd-lite\unins000.exe" /VERYSILENT     # 設定は残す
```

## ビルド

Go 1.27以降、設定画面には .NET 11 SDK、セットアップの作成には Inno Setup 6 が必要です。

```powershell
go vet ./...; go test ./...
go build -trimpath -ldflags "-s -w -H=windowsgui" -o omen-lcd-lite.exe .
dotnet build ui\OmenLcdLite.Settings.csproj -c Release -p:UseSharedCompilation=false
.\scripts\Build-Installer.ps1 -Version 1.0.0
```

テストは実機に触れません。`v1.0.0` のようなタグをpushすると、GitHub Actionsがセットアップを作り、まっさらなWindowsでインストール、更新、アンインストールを試してから公開します。

## 使い方

設定画面は `OmenLcdLite.Settings.exe`（インストール後はスタートメニューの「OMEN LCD Lite」）です。変更はその場で保存され、LCDにも反映されます。閉じても表示は続きます。

| コマンド | 内容 |
|---|---|
| `run`（既定） | 表示を続ける |
| `once` | 1枚だけ送る |
| `check` | 対応するLCDがあれば終了コード0、なければ8 |
| `detect` | LCD、HPヘルパー、センサーの検出結果。LCDには送らない |
| `templates` / `colors` | テンプレート / 配色の一覧（JSON） |
| `render --demo --out <ファイルまたはフォルダー>` | 画像を作るだけ |
| `reload` / `stop` | 設定の読み直し / 停止 |

## テンプレート

| 分類 | 数 | 例 |
|---|---|---|
| シンプル | 9 | `dual`、`rings`、`thin`、`dots`、`text` |
| かっこいい | 17 | `neon`、`hud`、`speed`、`reactor`、`radar`、`matrix`、`warp`、`flame` |
| かわいい | 19 | `cat`、`dog`、`rabbit`、`panda`、`ghost`、`hearts`、`aquarium`、`sakura` |
| 情報たっぷり | 18 | `overview`、`tiles`、`gpu-detail`、`cores`、`network`、`power`、`system` |
| 時計 | 12 | `analog`、`segments`、`flip`、`sky`、`calendar`、`cat-clock` |
| 画像 | 4 | `image`、`image-clock`、`image-rings`、`image-only` |

- 動物は使用率と温度で表情が変わります。使用率12%未満で眠り、70%以上で口を開け、80℃以上で汗をかきます。
- 動くテンプレートは毎秒5回以上で動きます。それより少ないと静止した絵になります。
- メモリ、ネットワーク、ディスク、稼働時間はWindowsから、GPUの電力・クロック・ファン・VRAMはNVIDIAのドライバーから読みます。読むのは表示中のテンプレートが使う値だけで、取れない値は `--` になります。

## 設定

設定は `%APPDATA%\omen-lcd-lite\config.json` に、オプション名をキーとして書きます。優先順は、コマンドライン、このファイル、インストール時の選択（プログラムと同じ場所の `defaults.json`）です。

| オプション | 既定値 | 内容 |
|---|---|---|
| `template` | `dual` | 表示の種類 |
| `colors` | `ember` | 配色。`ember`、`aurora`、`omen`、`gold`、`mono` |
| `background` | なし | 「画像」のテンプレートの背景（PNG/JPEG、8192ピクセルまで）。読めないときは標準の背景 |
| `fps` | `60` | 毎秒の更新回数（5〜60）。`0` は `interval` を使う |
| `interval` | `10s` | 更新間隔（1秒〜10分）。`fps` を書かずにこれだけ書いた場合も有効 |
| `fade` | `400ms` | 数字が次の値へ切り替わる時間（0〜1秒）。`0` はすぐに変える |
| `idle-off` | `5m` | PCを使わないときLCDを消すまでの時間（10秒〜24時間）。`0` は消さない |
| `sensor-interval` | `1s` | センサーを読む最短間隔 |
| `load-step` | `5` | 使用率を丸める単位（%） |
| `refresh` | `1m` | 絵が同じでも送り直す間隔。`0` は送り直さない |
| `quality` | `80` | JPEG品質 |
| `brightness` | `100` | 画面の明るさ（10〜100%）。接続時と約1分ごとに送る |
| `on-helper` | `wait` | HPヘルパーが動いているときの動作（下記） |
| `helper-check` / `helper-quiet` | `5s` / `4s` | ヘルパーの確認間隔 / 休止とみなす時間 |
| `helper-exe` | `OMENLCDDisplayHelper.exe` | 避けるプログラム（カンマ区切り） |
| `device` | `auto` | `auto` は実機で確認した `03f0:7397` だけ。同じプロトコルの `0416:7397`（未確認）は明示した場合だけ使う。ほかの機器は指定できない |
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

## 無操作での消灯

キーボードとマウス、XInput対応のゲームパッドを、`idle-off` の間だれも使わないと、LCDの明るさを0にして送信を止めます。触ると約0.3秒以内に気付き、明るさと絵を送り直します。

- XInputに対応しないゲームパッド（DualSenseの直接接続など）だけで遊ぶと、無操作とみなします。
- 動画を見ているだけの時間も無操作です。
- 停止や終了のときは、消灯したままにせず明るさを戻します。

## CPU温度

Windows標準の方法では取得できませんでした。次の順に探し、どちらもなければ使用率を表示します。

1. `cpu-temp-url`: 常駐の監視プログラムが返すJSON。例: `http://127.0.0.1:9124/metrics`。10秒ごとに読みます。指定できるのは `127.0.0.1` などのループバックアドレスだけです。
2. 起動中のMSI Afterburner。

80℃以上は黄、90℃以上は赤で表示します。

## 安全のための設計

- 最初にLCDを探します。機器の一覧を見るだけで、20秒待っても見つからなければ終了コード8で終わります。機種ID、表示用の区画、データ長がすべて合う機器にだけ送ります。
- 送るのは「保存せずに1枚表示する」命令と「画面の明るさ」の命令だけです。本体への保存、ファームウェア更新、ポンプ制御は実装していません。
- 送信が3回続けて失敗するか、LCDが見つからないときは送信をやめます。15秒後から最長5分まで間隔を延ばして試し、約1時間つながらなければ終了します。その間、状態ファイルは状態が変わったときしか書きません。
- 動作中に設定を読み直して誤りがあれば、前の設定のまま続けます。起動できなかった理由は `status.txt` に残ります。

HPとは無関係の非公式ツールです。自己責任で使ってください。
