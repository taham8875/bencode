# bencode

A simple Go library for encoding and decoding Bencode format.

Specs: <https://wiki.theory.org/BitTorrentSpecification#Bencoding>

## Installation

```bash
go get github.com/taham8875/bencode
```

## Usage

### Encoding

```go
import "github.com/taham8875/bencode"

// Encode a value
data, err := bencode.Encode(map[string]any{
    "name": "Alice",
    "age":  30,
})
```

### Decoding

```go
// Decode bencode data
value, err := bencode.Decode([]byte("d4:name5:Alice3:agei30ee"))
```

## Supported Types

- Integers (`int`, `int8`, `int16`, `int32`, `int64`)
- Strings and byte slices
- Lists (`[]any`)
- Dictionaries (`map[string]any`)
