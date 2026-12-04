# Development

## Onetime Setup

```sh
# init
go mod init github.com/tonygilkerson/infols

# Should run automatically
direnv allow
```

## Dev

```sh
# run
go run cmd/infols/main list

# Install
go install ./cmd/infols
```

## Setup

```sh
# Start inference serving in separate terminal
unsloth run --model unsloth/Qwen3.5-35B-A3B-MTP-GGUF:UD-Q3_K_XL \
    -c 49152 \
    -fa 1 \
    --parallel 1 \
    --load-mode none \
    --cache-type-k q4_0 \
    --cache-type-v q4_0 \
    --temp 0.7 \
    --top-p 0.8 \
    --top-k 20 \
    --repeat-penalty 1.08 \
    --reasoning off \
    --no-mmproj

# Start coding agent
unsloth start pi
```
