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
go run cmd/infols/main.go

# Install
go install ./cmd/infols
```

## Model Serving

### Tried and works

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

### Next

Thinking modes.

* Set `--reasoning off` for interactive coding, writing tests, and fast iterations.
* Switch `--reasoning on` when kicking off deep repository scans, tricky bug hunts, or multi-step refactoring plans.

* **Thinking Mode**: temperature=1.0, top_p=0.95, top_k=20, min_p=0.0, presence_penalty=0.0, repetition_penalty=1.0
* **Non-thinking Mode**: temperature=0.7, top_p=0.80, top_k=20, min_p=0.0, presence_penalty=1.5, repetition_penalty=1.0

```sh
# non thinking
unsloth run --model unsloth/Qwen4-35B-A3B-GGUF:UD-IQ4_XS \
    -c 49152 \
    -fa 1 \
    --parallel 1 \
    --load-mode none \
    --cache-type-k q4_0 \
    --cache-type-v q4_0 \
    --temp 0.7 \
    --top-p 0.8 \
    --top-k 20 \
    --min-p 0.0 \
    --presence-penalty 1.5 \
    --repeat-penalty 1.0 \
    --reasoning off \
    --no-mmproj

# thinking
unsloth run --model unsloth/Qwen4-35B-A3B-GGUF:UD-IQ4_XS \
    -c 49152 \
    -fa 1 \
    --parallel 1 \
    --load-mode none \
    --cache-type-k q4_0 \
    --cache-type-v q4_0 \
    --temp 1.0 \
    --top-p 0.95 \
    --top-k 20 \
    --min-p 0.0 \
    --presence-penalty 0.0 \
    --repeat-penalty 1.0 \
    --reasoning on \
    --no-mmproj

# thinking MLX
# unsloth run --model unsloth/Qwen4-35B-A3B-MLX-4bit \
unsloth run --model mlx-community/Qwen4-35B-A3B-3bit-text \
    -c 32768 \
    --parallel 1 \
    --load-mode none \
    --temp 1.0 \
    --top-p 0.95 \
    --top-k 20 \
    --min-p 0.0 \
    --presence-penalty 0.0 \
    --repeat-penalty 1.0 \
    --reasoning on \
    --no-mmproj
```
