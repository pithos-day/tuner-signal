# tuner-signal

チューナーの C/N を読んで HTTP の JSON で返す小さなサーバー。Linux で動く。
Mirakurun は C/N を返さず、読み方はチューナー（ドライバー）ごとに違うので、その違いをここで吸収する。
対応するチューナー:

- GV-M2TV（[MB8AC031-Driver のフォーク](https://github.com/pithos-day/MB8AC031-Driver)）: `mb8cfw-ctl signal` で読む
- [px4_drv](https://github.com/tsukumijima/px4_drv) で動くチューナー（PX-Q3PE5 など）: 受信している recpt1 が書くファイルを読む

## インストール

必要なもの: Docker。Docker を使わないときは Go 1.27 以上と、PATH の通った場所の `mb8cfw-ctl`。

GV-M2TV は USB から読むので、コンテナに `/dev/bus/usb` を渡す。ファイルを読むチューナーは、そのディレクトリを渡す（下の「recpt1 が書くファイルを読む」）。

```sh
docker build -t tuner-signal https://github.com/pithos-day/tuner-signal.git#v0.2.0
docker run -d --name tuner-signal -p 8084:8084 \
  -v /dev/bus/usb:/dev/bus/usb --device-cgroup-rule 'c 189:* rmw' \
  -e TUNER_SIGNAL_LISTEN=:8084 -e TUNER_SIGNAL_TUNERS=GV-M2TV=mb8:m2tv tuner-signal
```

Docker を使わないとき:

```sh
go install github.com/pithos-day/tuner-signal@v0.2.0
```

## 使い方

```sh
TUNER_SIGNAL_TUNERS=<名前>=<種類>:<引数>[,...] tuner-signal
```

- 名前は Mirakurun の `/api/tuners` の `name` と同じにしておくと、読む側で突き合わせられる

- `TUNER_SIGNAL_TUNERS`: 読むチューナー。種類は次のどちらか
  - `mb8`: 引数は `mb8cfw-ctl signal --dev` に渡すデバイスの名前（例 `GV-M2TV=mb8:m2tv`）
  - `file`: 引数は受信しているプロセスが書くファイルのパス（例 `PX-Q3PE5-T1=file:/run/tuner-signal/PX-Q3PE5-T1`）
- `TUNER_SIGNAL_LISTEN`: 待ち受けるアドレス（既定 `127.0.0.1:8084`）
- `MB8CFW_CTL`: `mb8cfw-ctl` のパス（既定 `mb8cfw-ctl`）

| 経路 | 返すもの |
| --- | --- |
| `GET /signal` | チューナーごとの C/N |
| `GET /healthz` | 204 |

例:

```sh
curl -s http://127.0.0.1:8084/signal
# {"tuners":[{"name":"GV-M2TV","locked":true,"cn":19.4,"updatedAt":1797458487761}]}
```

- `cn` は dB。ロックしていないときは `null`。読むのに失敗したときも `null` で、理由が `error` に入る
- `updatedAt` は読んだ時刻（Unix 時間のミリ秒）。値は 1 秒キャッシュする

### recpt1 が書くファイルを読む

px4_drv のデバイスは 1 つのプロセスしか開けないので、Mirakurun が受信している間は外から C/N を読めない。
そこで、受信している recpt1 に C/N を書かせて、それを読む。

1. [stz2012/recpt1](https://github.com/stz2012/recpt1)（コミット `77c7bce` で確認）に `patches/recpt1-signal-file.patch` を当ててビルドする

   ```sh
   git -C recpt1 apply /path/to/tuner-signal/patches/recpt1-signal-file.patch
   ```

2. Mirakurun の `tuners.yml` で、チューナーごとに違うファイルを `--signal-file` に渡す

   ```yaml
   command: recpt1 --device /dev/px4video2 --signal-file /run/tuner-signal/PX-Q3PE5-T1 <channel> - -
   ```

3. 同じディレクトリを tuner-signal からも読めるようにして、`TUNER_SIGNAL_TUNERS` に `file:` で書く

- recpt1 は受信している間、1 秒おきに `locked=1 cn=21.40` の 1 行を書き、受信を終えるとファイルを消す
- ファイルがないとき、更新が 3 秒より古いときは、受信していないものとして `locked` は `false`、`cn` は `null` を返す（受信していないチューナーの C/N は読めない）
- `locked` は px4_drv 0.7 以降の ioctl で読む。読めないドライバーでは `cn` だけを書き、`cn` があればロックしているものとして扱う

## 開発

```sh
go vet ./...
go test ./...
```

## ライセンス

MIT。`patches/recpt1-signal-file.patch` は recpt1 への変更なので、recpt1 のライセンス（GPL-3.0）に従う
