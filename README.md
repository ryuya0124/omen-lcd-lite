# omen-lcd-lite

HP OMEN デスクトップのLCD（USB HID `03F0:7397`、`LCD-PUMP`）に、CPU/GPUの温度と使用率を低い頻度で表示するWindows用ツールです。HPの `OMENLCDDisplayHelper.exe` は毎秒20枚以上のJPEGをディスクに書くため、その代わりとして作っています。

> **状態: 試作。実機での表示は未確認です。**
> 初回の試行は、SDKの `Init` を呼んでいなかったためLCDを開く前に失敗しました。コードは修正済みですが、修正後は実機で試していません。
> 1枚送るだけで表示が残るか、HPヘルパーと同時に接続できるかも未確認です。

## 必要なもの

- Windows x64、Go 1.27以降
- HP OMEN Gaming Hubが配置する `C:\ProgramData\HP\LCDDisplayHelper\bin\witmodSdkOther.dll`
  - 再配布の可否が不明なため、このリポジトリには**含めていません**。PCにあるものを読み込みます。場所が違う場合は `--sdk` で指定します。
  - 同じフォルダーの依存DLLも必要なので、単体でコピーしないでください。
- MSI Afterburner（温度と使用率の取得元）。起動していない場合は `--` と表示します。

## ビルドとテスト

```powershell
go test ./...
go vet ./...
go build -trimpath -ldflags "-s -w -H=windowsgui" -o omen-lcd-lite.exe .
```

テストは実機に触れません。

## 使い方

HPのヘルパーが動いている間は起動しません（終了コード4）。

```powershell
# 画像を作るだけ。LCDには送らない
.\omen-lcd-lite.exe render --work-dir R:\omen-lcd-lite

# 1枚だけ送る
.\omen-lcd-lite.exe once --work-dir R:\omen-lcd-lite --gpu GPU2

# 5秒ごとに更新し、10分で自動終了
.\omen-lcd-lite.exe run --work-dir R:\omen-lcd-lite --gpu GPU2 --interval 5s --max-time 10m

# 停止
.\omen-lcd-lite.exe stop
```

| オプション | 既定値 | 内容 |
|---|---|---|
| `--interval` | `5s` | 画像の更新間隔（5〜60秒） |
| `--keepalive` | `500ms` | 接続維持の信号の間隔。`0` で無効 |
| `--gpu` | `GPU1` | Afterburnerでの名前。内蔵GPUがあると `GPU2` の場合がある |
| `--work-dir` | `%TEMP%\omen-lcd-lite` | `frame.jpg` と `status.txt` の場所。RAMディスク推奨 |
| `--audio-state` | なし | LineInputLowLatencyの `state.json`。音の遅れが増えたら停止する |
| `--audio-limit` | `1` | 停止する増加数（遅れ＋再同期） |
| `--max-time` | `0` | 自動終了までの時間。`0` は無制限 |

## 安全のための設計

- 呼び出すSDK関数は `Init`、`OpenPath`、`SynchronizeImage`、`HidWriteBuff`（接続維持のみ）、`Close` だけです。本体への保存、ファームウェア更新、ポンプ制御の関数は読み込みません。
- 送信が3回続けて失敗するか、1回の呼び出しが5秒を超えたら終了します。自動で再起動しません。
- `frame.jpg` は同じファイルに上書きします。`status.txt` は開始時と終了時だけ書きます。
- 自動起動の登録はしません。

終了コード: `0` 正常、`1` 一般エラー、`2` 引数、`3` 起動済み、`4` HPヘルパー動作中、`8` LCDの通信、`10` 音の異常。

HPとは無関係の非公式ツールです。自己責任で使ってください。
