# go128-minor-changes

Go 1.28 の標準ライブラリとツールの小さな変更を、Go 1.27 と並べて動かすサンプルです。

Go 1.28 はまだリリースされていない (2027 年 2 月予定) ので、tip (開発版) のツールチェインが必要です。
`go1.28-devel_44c5f6a6a3` (2026-12-08 の master) と Go 1.27.0 で確認しています。

```
$ go install golang.org/dl/gotip@latest
$ gotip download
```

モジュールは `go 1.28` です。
Go 1.27 で動かす時は、`go` の行だけ `go 1.27` にした `go127.mod` を使います。

```
$ GOTOOLCHAIN=local go run -modfile=go127.mod ./unquote   # Go 1.27
$ gotip run ./unquote                                     # Go 1.28
```

## Go 1.27 と Go 1.28 で結果が変わる物

```
$ gotip run ./unquote      # strconv.Unquote(`'\xff'`) が "ÿ" (UTF-8) を返す様に
$ gotip run ./timezone     # time.Parse が "-03" や "+0545" の様な数字のゾーン名を解釈する
$ gotip run ./proxy        # http_proxy と HTTP_PROXY が両方ある時に小文字が勝つ
$ gotip run ./cancelreq    # Transport.CancelRequest が何もしなくなった (go.mod の go の行で切り替わる)
$ gotip run ./embedeof     # embed.FS のファイルの ReadAt が末尾より先で io.EOF を返す
$ gotip run ./encodedlen   # base64 の EncodedLen がオーバーフローで panic する
$ gotip run ./canseq       # reflect.Type.CanSeq が送信専用チャネルで false
$ gotip vet vet/bad.go     # scannererr / sqlrowserr (vet/bad.go は //go:build ignore)
```

`vet/bad.go` は長い行で `bufio.Scanner` が黙って止まる例にもなっています。

```
$ (echo first; head -c 70000 /dev/zero | tr '\0' x; echo; echo third) | gotip run vet/bad.go
```

## Go 1.28 の新しい API

```
$ gotip run ./fma32                  # math.FMA32 (GOAMD64=v3 や GOAMD64=local でも試す)
$ gotip run ./regexpiter             # Regexp.AllString などのイテレータと SplitSeq
$ gotip run ./mustparse              # url.MustParse
$ gotip run ./flagisset              # flag.FlagSet.All と Flag.IsSet
$ gotip run ./mapsgrow               # maps.Grow
$ gotip run ./handlerequest          # http.MethodQuery と Server.HandleRequest
$ gotip test -v ./subtest            # synctest.Subtest
```

`mapsgrow` と `regexpiter` のメモリの数値は実行毎に少し変わります。
