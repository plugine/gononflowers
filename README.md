# gononflowers

Go implementation of the Nonflowers generator.

## Build

```sh
cd gononflowers
go build -o gononflowers .
```

## Run

```sh
./gononflowers 1.png
./gononflowers 1.png --seed demo
./gononflowers --seed demo 1.png
```

The output is a PNG image. Omitting `--seed` generates a new random seed.

## HTTP Mode

```sh
./gononflowers --http 0.0.0.0:8089
```

Then request:

```text
http://127.0.0.1:8089/genflower
http://127.0.0.1:8089/genflower?seed=demo
```

`/genflower` returns a PNG directly and sends permissive cross-origin headers, so it can be embedded by any page with:

```html
<img src="http://127.0.0.1:8089/genflower">
```
