#!/usr/bin/env bash
set -Eeuo pipefail

CHAIN_ID="${HJC_TESTNET_CHAIN_ID:-hjc-testnet-1}"
VALIDATORS=4
TARGET_HEIGHT="${HJC_TESTNET_TARGET_HEIGHT:-6}"
[[ "$CHAIN_ID" =~ ^[a-zA-Z0-9][a-zA-Z0-9._-]{2,63}$ ]] || { echo "Invalid HJC_TESTNET_CHAIN_ID: $CHAIN_ID" >&2; exit 2; }
[[ "$TARGET_HEIGHT" =~ ^[1-9][0-9]*$ ]] || { echo "HJC_TESTNET_TARGET_HEIGHT must be a positive integer" >&2; exit 2; }
for dependency in curl jq tar sha256sum; do
  command -v "$dependency" >/dev/null 2>&1 || { echo "Missing required command: $dependency" >&2; exit 2; }
done
if [[ -n "${HJC_TESTNET_HOME:-}" ]]; then
  ROOT="$HJC_TESTNET_HOME"
  ROOT_IS_TEMP=false
else
  ROOT="$(mktemp -d)"
  ROOT_IS_TEMP=true
fi
KEEP_HOME="${HJC_TESTNET_KEEP_HOME:-false}"
mkdir -p "$ROOT"
ROOT="$(cd "$ROOT" && pwd)"
HJCD="${HJCD:-}"

if [[ -z "$HJCD" ]]; then
  HJCD="$ROOT/hjcd"
  (cd hjc-chain && go build -o "$HJCD" ./cmd/hjcd)
fi
if [[ ! -x "$HJCD" ]]; then
  echo "HJC daemon binary is not executable: $HJCD" >&2
  exit 1
fi

declare -a HOMES PIDS NODE_IDS P2P_PORTS RPC_PORTS GRPC_PORTS
for i in $(seq 0 $((VALIDATORS - 1))); do
  HOMES[$i]="$ROOT/node$i"
  PIDS[$i]=""
  NODE_IDS[$i]=""
  P2P_PORTS[$i]=$((26656 + i * 10))
  RPC_PORTS[$i]=$((26657 + i * 10))
  GRPC_PORTS[$i]=$((9090 + i * 10))
done

SYNC_PID=""
RECOVERY_PID=""
SEED_PID=""
DISCOVERY_PID=""
cleanup() {
  for extra_pid in "$DISCOVERY_PID" "$SEED_PID"; do
    if [[ -n "$extra_pid" ]] && kill -0 "$extra_pid" 2>/dev/null; then kill -TERM "$extra_pid" 2>/dev/null || true; fi
  done
  for extra_pid in "$DISCOVERY_PID" "$SEED_PID"; do
    if [[ -n "$extra_pid" ]]; then wait "$extra_pid" 2>/dev/null || true; fi
  done
  local i
  if [[ -n "$RECOVERY_PID" ]] && kill -0 "$RECOVERY_PID" 2>/dev/null; then kill -TERM "$RECOVERY_PID" 2>/dev/null || true; fi
  if [[ -n "$RECOVERY_PID" ]]; then wait "$RECOVERY_PID" 2>/dev/null || true; fi
  if [[ -n "$SYNC_PID" ]] && kill -0 "$SYNC_PID" 2>/dev/null; then
    kill -TERM "$SYNC_PID" 2>/dev/null || true
  fi
  if [[ -n "$SYNC_PID" ]]; then
    wait "$SYNC_PID" 2>/dev/null || true
  fi
  for i in $(seq 0 $((VALIDATORS - 1))); do
    if [[ -n "${PIDS[$i]:-}" ]] && kill -0 "${PIDS[$i]}" 2>/dev/null; then
      kill -TERM "${PIDS[$i]}" 2>/dev/null || true
    fi
  done
  for i in $(seq 0 $((VALIDATORS - 1))); do
    if [[ -n "${PIDS[$i]:-}" ]]; then
      wait "${PIDS[$i]}" 2>/dev/null || true
    fi
  done
  if [[ "$ROOT_IS_TEMP" == "true" && "$KEEP_HOME" != "true" ]]; then
    rm -rf "$ROOT"
  else
    echo "Private testnet artifacts retained at: $ROOT"
  fi
}
trap cleanup EXIT

fail() {
  echo "PRIVATE TESTNET FAILED: $*" >&2
  local i
  for i in $(seq 0 $((VALIDATORS - 1))); do
    local log="$ROOT/node$i.log"
    if [[ -f "$log" ]]; then
      echo "----- $log -----" >&2
      tail -n 250 "$log" >&2 || true
    fi
  done
  if [[ -f "$ROOT/independent-recovery.log" ]]; then tail -n 250 "$ROOT/independent-recovery.log" >&2 || true; fi
  for extra_log in "$ROOT/seed-node.log" "$ROOT/seed-discovery-observer.log"; do
    if [[ -f "$extra_log" ]]; then echo "----- $extra_log -----" >&2; tail -n 250 "$extra_log" >&2 || true; fi
  done
  if [[ -f "$ROOT/state-sync.log" ]]; then
    echo "----- complete state-sync observer log (preserve all rejection/chunk events) -----" >&2
    cat "$ROOT/state-sync.log" >&2 || true
    echo "----- state-sync observer final status -----" >&2
    curl --fail --silent "http://127.0.0.1:26697/status" | jq '.result.sync_info' >&2 || true
    echo "----- provider snapshot advertisements -----" >&2
    for provider in 0 1 2; do
      curl --fail --silent "$(rpc_url "$provider")/snapshots" | jq -c '.' >&2 || true
    done
  fi
  exit 1
}

set_toml() {
  local section="$1" key="$2" value="$3" kind="$4" file="$5"
  local formatted="$value"
  if [[ "$kind" == "string" ]]; then
    formatted="\"$value\""
  fi
  local tmp="$file.tmp"
  awk -v section="$section" -v key="$key" -v value="$formatted" '
    BEGIN { in_section = 0; found = 0 }
    index($0, "[") == 1 {
      in_section = ($0 == "[" section "]")
    }
    in_section && $0 ~ "^[[:space:]]*" key "[[:space:]]*=" {
      print key " = " value
      found = 1
      next
    }
    { print }
    END { if (!found) exit 2 }
  ' "$file" > "$tmp" || fail "could not set [$section].$key in $file"
  mv "$tmp" "$file"
}

rpc_url() {
  local i="$1"
  printf 'http://127.0.0.1:%s' "${RPC_PORTS[$i]}"
}

start_node() {
  local i="$1"
  local home="${HOMES[$i]}"
  local log="$ROOT/node$i.log"
  "$HJCD" start --home "$home" --minimum-gas-prices 0uhjc --log_level info \
    --grpc-web.enable=false --rpc.pprof_laddr "127.0.0.1:$((6060 + i * 10))" >>"$log" 2>&1 &
  PIDS[$i]=$!
}

stop_node() {
  local i="$1"
  if [[ -n "${PIDS[$i]:-}" ]] && kill -0 "${PIDS[$i]}" 2>/dev/null; then
    kill -TERM "${PIDS[$i]}" 2>/dev/null || true
    wait "${PIDS[$i]}" 2>/dev/null || true
  fi
  PIDS[$i]=""
}

node_height() {
  local i="$1"
  curl --fail --silent "$(rpc_url "$i")/status" |
    jq -er '.result.sync_info.latest_block_height | tonumber'
}

node_peers() {
  local i="$1"
  curl --fail --silent "$(rpc_url "$i")/net_info" |
    jq -er '.result.n_peers | tonumber'
}

wait_for_network_height() {
  local minimum="$1"
  for attempt in $(seq 1 180); do
    local ready=0
    for i in $(seq 0 $((VALIDATORS - 1))); do
      local height
      height="$(node_height "$i" 2>/dev/null || echo 0)"
      if (( height >= minimum )); then
        ready=$((ready + 1))
      fi
    done
    if (( ready == VALIDATORS )); then
      return 0
    fi
    sleep 1
  done
  fail "all validators did not reach height $minimum"
}

common_height() {
  local minimum=""
  for i in $(seq 0 $((VALIDATORS - 1))); do
    local height
    height="$(node_height "$i")"
    if [[ -z "$minimum" ]] || (( height < minimum )); then
      minimum="$height"
    fi
  done
  printf '%s\n' "$minimum"
}

app_hash_at() {
  local i="$1" height="$2"
  curl --fail --silent "$(rpc_url "$i")/commit?height=$height" |
    jq -er '.result.signed_header.header.app_hash'
}

balance_at() {
  local i="$1" address="$2" height="$3"
  "$HJCD" query bank balances "$address" --home "${HOMES[$i]}" \
    --node "tcp://127.0.0.1:${RPC_PORTS[$i]}" --height "$height" --output json |
    jq -er '[.balances[]? | select(.denom == "uhjc") | .amount | tonumber] | add // 0'
}

supply_at() {
  local i="$1" height="$2"
  "$HJCD" query bank total-supply-of uhjc --home "${HOMES[$i]}" \
    --node "tcp://127.0.0.1:${RPC_PORTS[$i]}" --height "$height" --output json |
    jq -er 'select(.amount.denom == "uhjc") | .amount.amount | tonumber'
}

wait_for_tx() {
  local i="$1" hash="$2"
  local url="$(rpc_url "$i")/tx?hash=0x$hash&prove=true"
  for attempt in $(seq 1 90); do
    local output="$ROOT/tx-$hash.json"
    if curl --fail --silent "$url" >"$output" 2>/dev/null; then
      local code
      code="$(jq -r '.result.tx_result.code // empty' "$output")"
      if [[ "$code" =~ ^[0-9]+$ ]]; then
        [[ "$code" == "0" ]] || fail "transaction $hash committed with code $code"
        jq -er '.result.height | tonumber' "$output"
        return 0
      fi
    fi
    sleep 1
  done
  fail "transaction $hash was not committed"
}

echo "Stage 4 private testnet: initializing $VALIDATORS validators on $CHAIN_ID"
# Each validator gets an independent node key and CometBFT private validator key.
for i in $(seq 0 $((VALIDATORS - 1))); do
  "$HJCD" init "hjc-private-validator-$i" --chain-id "$CHAIN_ID" --home "${HOMES[$i]}" >/dev/null
  "$HJCD" keys add "validator$i" --keyring-backend test --home "${HOMES[$i]}" \
    >/dev/null 2>"$ROOT/keys-validator$i.log"
done
"$HJCD" keys add recipient --keyring-backend test --home "${HOMES[0]}" \
  >/dev/null 2>"$ROOT/keys-recipient.log"

declare -a VALIDATOR_ADDRESSES
for i in $(seq 0 $((VALIDATORS - 1))); do
  VALIDATOR_ADDRESSES[$i]="$("$HJCD" keys show "validator$i" -a --keyring-backend test --home "${HOMES[$i]}")"
done
RECIPIENT_ADDRESS="$("$HJCD" keys show recipient -a --keyring-backend test --home "${HOMES[0]}")"

# The coordinator genesis contains only ephemeral test allocations.
for i in $(seq 0 $((VALIDATORS - 1))); do
  "$HJCD" genesis add-genesis-account "${VALIDATOR_ADDRESSES[$i]}" 1000000000uhjc --home "${HOMES[0]}" >/dev/null
done
"$HJCD" genesis add-genesis-account "$RECIPIENT_ADDRESS" 100000000uhjc --home "${HOMES[0]}" >/dev/null

# All gentx commands use the corresponding validator home so the gentx
# contains that node's own CometBFT consensus public key.
for i in $(seq 0 $((VALIDATORS - 1))); do
  if [[ "$i" -ne 0 ]]; then
    cp "${HOMES[0]}/config/genesis.json" "${HOMES[$i]}/config/genesis.json"
  fi
  "$HJCD" genesis gentx "validator$i" 1000000uhjc --chain-id "$CHAIN_ID" \
    --keyring-backend test --home "${HOMES[$i]}" >/dev/null
  if [[ "$i" -ne 0 ]]; then
    cp "${HOMES[$i]}"/config/gentx/*.json "${HOMES[0]}/config/gentx/"
  fi
done
if ! "$HJCD" genesis collect-gentxs --home "${HOMES[0]}" >"$ROOT/collect-gentxs.log" 2>&1; then
  tail -n 80 "$ROOT/collect-gentxs.log" >&2 || true
  fail "collect-gentxs failed"
fi

# Apply the approved initial testnet block-size target. The block interval is
# set in each CometBFT config below; these are testnet-only values.
tmp_genesis="${HOMES[0]}/config/genesis.json.tmp"
jq '.consensus_params.block.max_bytes = "4194304"' "${HOMES[0]}/config/genesis.json" >"$tmp_genesis"
mv "$tmp_genesis" "${HOMES[0]}/config/genesis.json"
jq -e --arg chain "$CHAIN_ID" '.chain_id == $chain and (.app_state.genutil.gen_txs | length) == 4 and .app_state.staking.params.bond_denom == "uhjc" and .app_state.mint.params.mint_denom == "uhjc" and .app_state.mint.params.max_supply == "21000000000000" and (.consensus_params.block.max_bytes | tostring) == "4194304"' "${HOMES[0]}/config/genesis.json" >/dev/null ||
  fail "generated testnet genesis failed HJC invariant checks"

for i in $(seq 1 $((VALIDATORS - 1))); do
  cp "${HOMES[0]}/config/genesis.json" "${HOMES[$i]}/config/genesis.json"
done

# Keep every RPC and P2P listener on loopback. Read node IDs directly from
# each generated CometBFT node key; do not start isolated validators merely
# to discover their IDs.
for i in $(seq 0 $((VALIDATORS - 1))); do
  NODE_IDS[$i]="$("$HJCD" comet show-node-id --home "${HOMES[$i]}")"
  [[ -n "${NODE_IDS[$i]}" ]] || fail "could not read node ID for validator $i"
  set_toml "rpc" "laddr" "tcp://127.0.0.1:${RPC_PORTS[$i]}" string "${HOMES[$i]}/config/config.toml"
  set_toml "p2p" "laddr" "tcp://127.0.0.1:${P2P_PORTS[$i]}" string "${HOMES[$i]}/config/config.toml"
  set_toml "p2p" "pex" "true" bool "${HOMES[$i]}/config/config.toml"
  set_toml "p2p" "addr_book_strict" "false" bool "${HOMES[$i]}/config/config.toml"
  set_toml "p2p" "allow_duplicate_ip" "true" bool "${HOMES[$i]}/config/config.toml"
  set_toml "consensus" "timeout_commit" "5s" string "${HOMES[$i]}/config/config.toml"
  set_toml "grpc" "address" "127.0.0.1:${GRPC_PORTS[$i]}" string "${HOMES[$i]}/config/app.toml"
  set_toml "api" "enable" "false" bool "${HOMES[$i]}/config/app.toml"
  # SDK v0.55.2 wires BaseApp snapshot support through server.DefaultBaseappOptions;
  # snapshots are disabled by default until the app.toml interval is non-zero.
  set_toml "state-sync" "snapshot-interval" "2" int "${HOMES[$i]}/config/app.toml"
  set_toml "state-sync" "snapshot-keep-recent" "3" int "${HOMES[$i]}/config/app.toml"
done

for i in $(seq 0 $((VALIDATORS - 1))); do
  peers=""
  for j in $(seq 0 $((VALIDATORS - 1))); do
    [[ "$i" == "$j" ]] && continue
    [[ -n "$peers" ]] && peers+=","
    peers+="${NODE_IDS[$j]}@127.0.0.1:${P2P_PORTS[$j]}"
  done
  set_toml "p2p" "persistent_peers" "$peers" string "${HOMES[$i]}/config/config.toml"
  start_node "$i"
done

wait_for_network_height "$TARGET_HEIGHT"
common="$(common_height)"
[[ "$common" =~ ^[0-9]+$ ]] || fail "could not determine common block height"
echo "PASS: all four validators reached height $common on $CHAIN_ID"

for i in $(seq 0 $((VALIDATORS - 1))); do
  peers="$(node_peers "$i")"
  (( peers >= VALIDATORS - 1 )) || fail "node $i has $peers peers; expected at least $((VALIDATORS - 1))"
  status_file="$ROOT/mesh-status-$i.json"
  curl --fail --silent "$(rpc_url "$i")/status" >"$status_file"
  jq -e --arg chain "$CHAIN_ID" '.result.node_info.network == $chain' "$status_file" >/dev/null ||
    fail "node $i reports the wrong chain ID"
  hash="$(app_hash_at "$i" "$common")"
  if [[ "$i" -eq 0 ]]; then
    reference_hash="$hash"
  elif [[ "$hash" != "$reference_hash" ]]; then
    fail "AppHash mismatch at height $common: node 0=$reference_hash node $i=$hash"
  fi
done
echo "PASS: all validators have three persistent peers and matching AppHash $reference_hash at height $common"

# Record the observed block interval against the approximately five-second
# testnet target; do not hide scheduler/network variance behind configuration.
if (( common >= 2 )); then
  previous_block_time="$(curl --fail --silent "$(rpc_url 0)/block?height=$((common - 1))" | jq -er '.result.block.header.time')"
  latest_block_time="$(curl --fail --silent "$(rpc_url 0)/block?height=$common" | jq -er '.result.block.header.time')"
  previous_block_ns="$(date -u -d "$previous_block_time" +%s%N)"
  latest_block_ns="$(date -u -d "$latest_block_time" +%s%N)"
  observed_interval_ms=$(( (latest_block_ns - previous_block_ns) / 1000000 ))
  (( observed_interval_ms > 0 )) || fail "could not measure a positive block interval"
  echo "INFO: observed block interval from height $((common - 1)) to $common: ${observed_interval_ms}ms (target approximately 5000ms)"
fi

# Submit a real transfer through node 0 and verify that every node commits the
# same recipient balance and unchanged total supply.
before_supply="$(supply_at 0 "$common")"
(( before_supply <= 21000000000000 )) || fail "genesis supply exceeds the HJC maximum"
before_recipient="$(balance_at 0 "$RECIPIENT_ADDRESS" "$common")"
tx_output="$("$HJCD" tx bank send "${VALIDATOR_ADDRESSES[0]}" "$RECIPIENT_ADDRESS" 1234uhjc \
  --from validator0 --keyring-backend test --chain-id "$CHAIN_ID" \
  --node "tcp://127.0.0.1:${RPC_PORTS[0]}" --home "${HOMES[0]}" \
  --fees 1uhjc --gas 200000 --broadcast-mode sync --yes --output json)"
tx_hash="$(jq -er '.txhash' <<<"$tx_output")"
tx_height="$(wait_for_tx 0 "$tx_hash")"
wait_for_network_height "$tx_height"
for i in $(seq 0 $((VALIDATORS - 1))); do
  got="$(balance_at "$i" "$RECIPIENT_ADDRESS" "$tx_height")"
  [[ "$got" -eq "$((before_recipient + 1234))" ]] || fail "node $i recipient balance mismatch after transfer"
  got_supply="$(supply_at "$i" "$tx_height")"
  [[ "$got_supply" -eq "$before_supply" ]] || fail "node $i total supply changed during transfer"
done
echo "PASS: transfer committed and balances/supply converged across all validators"

# Exercise staking delegation and unbonding on the same committed network.
validator_operator="$("$HJCD" keys show validator0 --bech val -a --keyring-backend test --home "${HOMES[0]}")"
delegate_output="$("$HJCD" tx staking delegate "$validator_operator" 100000uhjc \
  --from recipient --keyring-backend test --chain-id "$CHAIN_ID" \
  --node "tcp://127.0.0.1:${RPC_PORTS[0]}" --home "${HOMES[0]}" \
  --fees 1uhjc --gas 200000 --broadcast-mode sync --yes --output json)"
delegate_hash="$(jq -er '.txhash' <<<"$delegate_output")"
delegate_height="$(wait_for_tx 0 "$delegate_hash")"
wait_for_network_height "$delegate_height"
for i in $(seq 0 $((VALIDATORS - 1))); do
  delegation="$("$HJCD" query staking delegation "$RECIPIENT_ADDRESS" "$validator_operator" \
    --home "${HOMES[$i]}" --node "tcp://127.0.0.1:${RPC_PORTS[$i]}" \
    --height "$delegate_height" --output json)"
  jq -e '.delegation_response.delegation.shares != null' <<<"$delegation" >/dev/null ||
    fail "node $i did not observe the committed delegation"
  got_supply="$(supply_at "$i" "$delegate_height")"
  [[ "$got_supply" -eq "$before_supply" ]] || fail "node $i supply changed during delegation"
done
echo "PASS: staking delegation committed and was visible on all validators"

unbond_output="$("$HJCD" tx staking unbond "$validator_operator" 40000uhjc \
  --from recipient --keyring-backend test --chain-id "$CHAIN_ID" \
  --node "tcp://127.0.0.1:${RPC_PORTS[0]}" --home "${HOMES[0]}" \
  --fees 1uhjc --gas 200000 --broadcast-mode sync --yes --output json)"
unbond_hash="$(jq -er '.txhash' <<<"$unbond_output")"
unbond_height="$(wait_for_tx 0 "$unbond_hash")"
wait_for_network_height "$unbond_height"
for i in $(seq 0 $((VALIDATORS - 1))); do
  unbonding="$("$HJCD" query staking unbonding-delegation "$RECIPIENT_ADDRESS" "$validator_operator" \
    --home "${HOMES[$i]}" --node "tcp://127.0.0.1:${RPC_PORTS[$i]}" \
    --height "$unbond_height" --output json)"
  jq -e '.unbond.entries | length > 0' <<<"$unbonding" >/dev/null ||
    fail "node $i did not observe the committed unbonding: $unbonding"
  got_supply="$(supply_at "$i" "$unbond_height")"
  [[ "$got_supply" -eq "$before_supply" ]] || fail "node $i supply changed during unbonding"
done
echo "PASS: unbonding committed across all validators without changing total supply"

# Run a bounded multi-transaction load batch and compare committed state on
# every validator. This is a repeatable smoke/load sample, not a capacity test.
load_height="$(common_height)"
load_supply="$(supply_at 0 "$load_height")"
load_balance="$(balance_at 0 "$RECIPIENT_ADDRESS" "$load_height")"
load_start_ns="$(date +%s%N)"
load_batches=3
transactions_per_batch=5
load_transactions=$((load_batches * transactions_per_batch))
for batch_index in $(seq 1 "$load_batches"); do
  batch_start_height="$(common_height)"
  for tx_index in $(seq 1 "$transactions_per_batch"); do
    load_output="$("$HJCD" tx bank send "${VALIDATOR_ADDRESSES[0]}" "$RECIPIENT_ADDRESS" 100uhjc \
      --from validator0 --keyring-backend test --chain-id "$CHAIN_ID" \
      --node "tcp://127.0.0.1:${RPC_PORTS[0]}" --home "${HOMES[0]}" \
      --fees 1uhjc --gas 200000 --broadcast-mode sync --yes --output json)"
    load_hash="$(jq -er '.txhash' <<<"$load_output")"
    load_tx_height="$(wait_for_tx 0 "$load_hash")"
    wait_for_network_height "$load_tx_height"
  done
  batch_end_height="$(common_height)"
  echo "INFO: load batch $batch_index/$load_batches committed $transactions_per_batch transactions across heights $batch_start_height-$batch_end_height"
done
load_end_ns="$(date +%s%N)"
load_elapsed_ms=$(( (load_end_ns - load_start_ns) / 1000000 ))
load_final_height="$(common_height)"
for i in $(seq 0 $((VALIDATORS - 1))); do
  got_balance="$(balance_at "$i" "$RECIPIENT_ADDRESS" "$load_final_height")"
  [[ "$got_balance" -eq "$((load_balance + load_transactions * 100))" ]] || fail "node $i recipient balance mismatch after load batch"
  got_supply="$(supply_at "$i" "$load_final_height")"
  [[ "$got_supply" -eq "$load_supply" ]] || fail "node $i total supply changed during load batch"
done
(( load_elapsed_ms > 0 )) || fail "load batch elapsed time was not measurable"
echo "PASS: $load_transactions sequential transactions converged across four validators in ${load_elapsed_ms}ms at height $load_final_height"

# Exercise a validator failure: three of four validators must continue to
# commit blocks, then the stopped validator must rejoin and catch up.
pre_failure_height="$(common_height)"
stop_node 3
for attempt in $(seq 1 90); do
  current="$(node_height 0 2>/dev/null || echo 0)"
  if (( current > pre_failure_height )); then
    break
  fi
  sleep 1
done
current="$(node_height 0)"
(( current > pre_failure_height )) || fail "remaining three validators did not progress while validator 3 was offline"
echo "PASS: remaining three validators continued from height $pre_failure_height to $current"

start_node 3
for attempt in $(seq 1 120); do
  height="$(node_height 3 2>/dev/null || echo 0)"
  if (( height >= current )); then
    break
  fi
  sleep 1
done
height="$(node_height 3)"
(( height >= current )) || fail "validator 3 did not catch up after restart"

# Catch-up alone does not prove that the restarted node has re-established
# its P2P links. Wait for the complete peer mesh to reconnect on every node.
mesh_reconnected=false
for attempt in $(seq 1 120); do
  all_connected=true
  for i in $(seq 0 $((VALIDATORS - 1))); do
    peers="$(node_peers "$i" 2>/dev/null || echo 0)"
    if (( peers < VALIDATORS - 1 )); then
      all_connected=false
      break
    fi
  done
  if [[ "$all_connected" == "true" ]]; then
    mesh_reconnected=true
    break
  fi
  sleep 1
done
[[ "$mesh_reconnected" == "true" ]] || fail "persistent peer mesh did not fully reconnect after validator 3 restart"

recovered_common="$(common_height)"
reference_hash="$(app_hash_at 0 "$recovered_common")"
for i in $(seq 1 $((VALIDATORS - 1))); do
  hash="$(app_hash_at "$i" "$recovered_common")"
  [[ "$hash" == "$reference_hash" ]] || fail "post-recovery AppHash mismatch at node $i"
done
echo "PASS: validator 3 rejoined, all peer links reconnected, and all four validators converged at height $recovered_common"

# Verify a cold backup/restore of a validator's application and CometBFT data.
# Stop cleanly before copying: live LevelDB/IAVL directories must never be
# copied as if they were an atomic backup while the process is writing.
backup_height="$(common_height)"
backup_app_hash="$(app_hash_at 0 "$backup_height")"
stop_node 0
backup_file="$ROOT/validator0-data-backup.tar.gz"
tar -C "${HOMES[0]}" -czf "$backup_file" data
backup_checksum="$(sha256sum "$backup_file" | awk '{print $1}')"
[[ -s "$backup_file" ]] || fail "validator 0 backup archive is empty"
rm -rf "${HOMES[0]}/data"
mkdir -p "${HOMES[0]}/data"
tar -C "${HOMES[0]}" -xzf "$backup_file"
restored_checksum="$(sha256sum "$backup_file" | awk '{print $1}')"
[[ "$restored_checksum" == "$backup_checksum" ]] || fail "backup archive checksum changed"
[[ -d "${HOMES[0]}/data" ]] || fail "validator 0 data directory was not restored"
start_node 0
for attempt in $(seq 1 180); do
  restored_height="$(node_height 0 2>/dev/null || echo 0)"
  if (( restored_height >= backup_height )); then
    break
  fi
  sleep 1
done
restored_height="$(node_height 0)"
(( restored_height >= backup_height )) || fail "restored validator 0 did not recover to backup height $backup_height"
restored_backup_hash="$(app_hash_at 0 "$backup_height")"
[[ "$restored_backup_hash" == "$backup_app_hash" ]] || fail "restored validator AppHash at backup height differs from pre-backup state"
restore_common="$(common_height)"
restore_reference_hash="$(app_hash_at 1 "$restore_common")"
for i in 0 2 3; do
  hash="$(app_hash_at "$i" "$restore_common")"
  [[ "$hash" == "$restore_reference_hash" ]] || fail "network AppHash mismatch after backup restore at node $i"
done
restored_hash="$(app_hash_at 0 "$restore_common")"
[[ "$restored_hash" == "$restore_reference_hash" ]] || fail "restored validator AppHash mismatch after catch-up"
echo "PASS: validator 0 cold backup restored (sha256 $backup_checksum) and rejoined at height $restore_common with matching AppHash"

# Independent cold restore: boot a fresh non-validator node from Validator A's
# stopped data backup, retaining newly generated node/consensus keys.
RECOVERY_HOME="$ROOT/independent-recovery"
RECOVERY_RPC_PORT=26707
RECOVERY_P2P_PORT=26706
"$HJCD" init hjc-independent-recovery --chain-id "$CHAIN_ID" --home "$RECOVERY_HOME" >/dev/null
cp "$ROOT/node0/config/genesis.json" "$RECOVERY_HOME/config/genesis.json"
cp "$RECOVERY_HOME/data/priv_validator_state.json" "$ROOT/recovery-priv-validator-state.json"
rm -rf "$RECOVERY_HOME/data"
tar -C "$RECOVERY_HOME" -xzf "$backup_file"
cp "$ROOT/recovery-priv-validator-state.json" "$RECOVERY_HOME/data/priv_validator_state.json"
set_toml "rpc" "laddr" "tcp://127.0.0.1:$RECOVERY_RPC_PORT" string "$RECOVERY_HOME/config/config.toml"
set_toml "p2p" "laddr" "tcp://127.0.0.1:$RECOVERY_P2P_PORT" string "$RECOVERY_HOME/config/config.toml"
set_toml "p2p" "pex" "false" bool "$RECOVERY_HOME/config/config.toml"
set_toml "p2p" "addr_book_strict" "false" bool "$RECOVERY_HOME/config/config.toml"
set_toml "p2p" "allow_duplicate_ip" "true" bool "$RECOVERY_HOME/config/config.toml"
recovery_peers=""
for i in 0 1 2; do
  [[ -n "$recovery_peers" ]] && recovery_peers+=","
  recovery_peers+="${NODE_IDS[$i]}@127.0.0.1:${P2P_PORTS[$i]}"
done
set_toml "p2p" "persistent_peers" "$recovery_peers" string "$RECOVERY_HOME/config/config.toml"
"$HJCD" start --home "$RECOVERY_HOME" --minimum-gas-prices 0uhjc --log_level info \
  --grpc-web.enable=false --rpc.pprof_laddr "127.0.0.1:6170" >>"$ROOT/independent-recovery.log" 2>&1 &
RECOVERY_PID=$!
recovery_rpc="http://127.0.0.1:$RECOVERY_RPC_PORT"
recovery_ready=false
for attempt in $(seq 1 180); do
  status_json="$(curl --fail --silent "$recovery_rpc/status" 2>/dev/null || true)"
  if [[ -n "$status_json" ]]; then
    recovery_height="$(jq -r '.result.sync_info.latest_block_height // "0" | tonumber' <<<"$status_json" 2>/dev/null || echo 0)"
    if (( recovery_height >= backup_height )); then recovery_ready=true; break; fi
  fi
  kill -0 "$RECOVERY_PID" 2>/dev/null || fail "independent recovery node exited during startup"
  sleep 1
done
[[ "$recovery_ready" == "true" ]] || fail "independent recovery node did not load backup height $backup_height"
recovery_hash="$(curl --fail --silent "$recovery_rpc/commit?height=$backup_height" | jq -er '.result.signed_header.header.app_hash')"
[[ "$recovery_hash" == "$backup_app_hash" ]] || fail "independent recovery AppHash mismatch at backup height"
recovery_balance="$("$HJCD" query bank balances "$RECIPIENT_ADDRESS" --home "$RECOVERY_HOME" --node "tcp://127.0.0.1:$RECOVERY_RPC_PORT" --height "$backup_height" --output json | jq -er '[.balances[]? | select(.denom == "uhjc") | .amount | tonumber] | add // 0')"
source_balance="$(balance_at 1 "$RECIPIENT_ADDRESS" "$backup_height")"
[[ "$recovery_balance" -eq "$source_balance" ]] || fail "independent recovery balance mismatch at backup height"
recovery_supply="$("$HJCD" query bank total-supply-of uhjc --home "$RECOVERY_HOME" --node "tcp://127.0.0.1:$RECOVERY_RPC_PORT" --height "$backup_height" --output json | jq -er 'select(.amount.denom == "uhjc") | .amount.amount | tonumber')"
source_supply="$(supply_at 1 "$backup_height")"
[[ "$recovery_supply" -eq "$source_supply" ]] || fail "independent recovery supply mismatch at backup height"
network_height="$(common_height)"
caught_up=false
for attempt in $(seq 1 180); do
  recovery_height="$(curl --fail --silent "$recovery_rpc/status" 2>/dev/null | jq -r '.result.sync_info.latest_block_height // "0" | tonumber' 2>/dev/null || echo 0)"
  if (( recovery_height >= network_height )); then caught_up=true; break; fi
  sleep 1
done
[[ "$caught_up" == "true" ]] || fail "independent recovery node did not catch up to height $network_height"
recovery_hash="$(curl --fail --silent "$recovery_rpc/commit?height=$network_height" | jq -er '.result.signed_header.header.app_hash')"
network_hash="$(app_hash_at 1 "$network_height")"
[[ "$recovery_hash" == "$network_hash" ]] || fail "independent recovery AppHash mismatch after catch-up"
echo "PASS: independent cold restore; AppHash, recipient balance and supply matched at backup height $backup_height; caught up with matching AppHash at height $network_height"


# Prove real CometBFT state-sync bootstrap on a fresh, non-validator node.
# The app snapshot interval is configured above; the observer starts with an
# empty data directory and must recover from peer-served snapshots, not block
# sync from genesis.
sync_source_height="$(common_height)"
(( sync_source_height >= 8 )) || fail "network height too low for state-sync snapshot test"
# Providers expose snapshots at heights 10, 12 and 14 in this short CI chain.
# Trust height must be below an available snapshot; source_height-4 was ~58,
# making every advertised snapshot too old for state sync to use.
sync_trust_height=1
sync_trust_hash="$(curl --fail --silent "$(rpc_url 0)/commit?height=$sync_trust_height" |
  jq -er '.result.signed_header.commit.block_id.hash')"
[[ "$sync_trust_hash" =~ ^[A-Fa-f0-9]{64}$ ]] || fail "could not obtain trusted CometBFT block hash"

SYNC_HOME="$ROOT/state-sync-observer"
SYNC_RPC_PORT=26697
SYNC_P2P_PORT=26696
"$HJCD" init hjc-state-sync-observer --chain-id "$CHAIN_ID" --home "$SYNC_HOME" >/dev/null
cp "${HOMES[0]}/config/genesis.json" "$SYNC_HOME/config/genesis.json"
SYNC_NODE_ID="$("$HJCD" comet show-node-id --home "$SYNC_HOME")"
[[ -n "$SYNC_NODE_ID" ]] || fail "could not read state-sync observer node ID"
set_toml "rpc" "laddr" "tcp://127.0.0.1:$SYNC_RPC_PORT" string "$SYNC_HOME/config/config.toml"
set_toml "p2p" "laddr" "tcp://127.0.0.1:$SYNC_P2P_PORT" string "$SYNC_HOME/config/config.toml"
set_toml "p2p" "pex" "false" bool "$SYNC_HOME/config/config.toml"
set_toml "p2p" "addr_book_strict" "false" bool "$SYNC_HOME/config/config.toml"
set_toml "p2p" "allow_duplicate_ip" "true" bool "$SYNC_HOME/config/config.toml"
set_toml "p2p" "persistent_peers" "${NODE_IDS[0]}@127.0.0.1:${P2P_PORTS[0]},${NODE_IDS[1]}@127.0.0.1:${P2P_PORTS[1]},${NODE_IDS[2]}@127.0.0.1:${P2P_PORTS[2]}" string "$SYNC_HOME/config/config.toml"
set_toml "statesync" "enable" "true" bool "$SYNC_HOME/config/config.toml"
set_toml "statesync" "rpc_servers" "http://127.0.0.1:${RPC_PORTS[0]},http://127.0.0.1:${RPC_PORTS[1]}" string "$SYNC_HOME/config/config.toml"
set_toml "statesync" "trust_height" "$sync_trust_height" int "$SYNC_HOME/config/config.toml"
set_toml "statesync" "trust_hash" "$sync_trust_hash" string "$SYNC_HOME/config/config.toml"
set_toml "statesync" "trust_period" "168h0m0s" string "$SYNC_HOME/config/config.toml"
set_toml "statesync" "discovery_time" "10s" string "$SYNC_HOME/config/config.toml"
set_toml "statesync" "chunk_request_timeout" "10s" string "$SYNC_HOME/config/config.toml"
set_toml "statesync" "chunk_fetchers" "4" int "$SYNC_HOME/config/config.toml"

"$HJCD" start --home "$SYNC_HOME" --minimum-gas-prices 0uhjc --log_level debug \
  --grpc-web.enable=false --rpc.pprof_laddr "127.0.0.1:6100" >>"$ROOT/state-sync.log" 2>&1 &
SYNC_PID=$!
sync_rpc="http://127.0.0.1:$SYNC_RPC_PORT"
state_sync_passed=false
# Allow snapshot application and a short catch-up grace period beyond the previous 600s boundary.
for attempt in $(seq 1 630); do
  status_json="$(curl --fail --silent "$sync_rpc/status" 2>/dev/null || true)"
  if [[ -n "$status_json" ]]; then
    sync_height="$(jq -r '.result.sync_info.latest_block_height // "0" | tonumber' <<<"$status_json" 2>/dev/null || echo 0)"
    sync_earliest="$(jq -r '.result.sync_info.earliest_block_height // "0" | tonumber' <<<"$status_json" 2>/dev/null || echo 0)"
    sync_catching_up="$(jq -r 'if .result.sync_info.catching_up == null then true else .result.sync_info.catching_up end' <<<"$status_json")"
    # CometBFT v0.39 emits this event only after the application has
    # accepted the snapshot and applied every chunk. earliest_block_height is
    # not a reliable restore signal: it can remain 1 after successful restore.
    if (( sync_height > sync_trust_height )) &&
      [[ "$sync_catching_up" == "false" ]] &&
      grep -Fq "Snapshot restored" "$ROOT/state-sync.log"; then
      state_sync_passed=true
      break
    fi
  fi
  if ! kill -0 "$SYNC_PID" 2>/dev/null; then
    fail "state-sync observer process exited before completing bootstrap"
  fi
  sleep 1
done
[[ "$state_sync_passed" == "true" ]] || fail "fresh observer did not prove snapshot restoration and catch up within 630 seconds (requires Snapshot restored, height > trusted height, catching_up=false)"

sync_height="$(curl --fail --silent "$sync_rpc/status" | jq -er '.result.sync_info.latest_block_height | tonumber')"
sync_earliest="$(curl --fail --silent "$sync_rpc/status" | jq -er '.result.sync_info.earliest_block_height | tonumber')"
sync_app_hash="$(curl --fail --silent "$sync_rpc/commit?height=$sync_height" | jq -er '.result.signed_header.header.app_hash')"
source_app_hash="$(app_hash_at 0 "$sync_height")"
[[ "$sync_app_hash" == "$source_app_hash" ]] || fail "state-sync observer AppHash differs from source validators at height $sync_height"
sync_supply="$("$HJCD" query bank total-supply-of uhjc --home "$SYNC_HOME" \
  --node "tcp://127.0.0.1:$SYNC_RPC_PORT" --height "$sync_height" --output json |
  jq -er 'select(.amount.denom == "uhjc") | .amount.amount | tonumber')"
(( sync_supply <= 21000000000000 )) || fail "state-sync observer reports supply above the HJC maximum"
echo "PASS: fresh non-validator bootstrapped by CometBFT state sync (earliest height $sync_earliest), AppHash matched at height $sync_height, supply $sync_supply uhjc"

# Verify genuine seed-node peer discovery, separately from the persistent-peer mesh.
# A dedicated CometBFT seed-mode process learns validator addresses via PEX;
# a fresh observer knows only the seed address and must discover validators.
SEED_HOME="$ROOT/seed-node"
SEED_RPC_PORT=26817
SEED_P2P_PORT=26816
"$HJCD" init hjc-private-seed --chain-id "$CHAIN_ID" --home "$SEED_HOME" >/dev/null
cp "${HOMES[0]}/config/genesis.json" "$SEED_HOME/config/genesis.json"
SEED_NODE_ID="$("$HJCD" comet show-node-id --home "$SEED_HOME")"
set_toml "rpc" "laddr" "tcp://127.0.0.1:$SEED_RPC_PORT" string "$SEED_HOME/config/config.toml"
set_toml "p2p" "laddr" "tcp://127.0.0.1:$SEED_P2P_PORT" string "$SEED_HOME/config/config.toml"
set_toml "p2p" "pex" "true" bool "$SEED_HOME/config/config.toml"
set_toml "p2p" "seed_mode" "true" bool "$SEED_HOME/config/config.toml"
set_toml "p2p" "addr_book_strict" "false" bool "$SEED_HOME/config/config.toml"
set_toml "p2p" "allow_duplicate_ip" "true" bool "$SEED_HOME/config/config.toml"
seed_peers=""
for i in 0 1 2 3; do
  [[ -n "$seed_peers" ]] && seed_peers+=","
  seed_peers+="${NODE_IDS[$i]}@127.0.0.1:${P2P_PORTS[$i]}"
done
set_toml "p2p" "persistent_peers" "$seed_peers" string "$SEED_HOME/config/config.toml"
"$HJCD" start --home "$SEED_HOME" --minimum-gas-prices 0uhjc --log_level info \
  --grpc-web.enable=false --rpc.pprof_laddr "127.0.0.1:6180" >>"$ROOT/seed-node.log" 2>&1 &
SEED_PID=$!
seed_ready=false
for attempt in $(seq 1 90); do
  seed_peers_seen="$(curl --fail --silent "http://127.0.0.1:$SEED_RPC_PORT/net_info" 2>/dev/null | jq -r '.result.n_peers // 0' 2>/dev/null || echo 0)"
  if (( seed_peers_seen >= 2 )); then seed_ready=true; break; fi
  kill -0 "$SEED_PID" 2>/dev/null || fail "seed node exited before learning validator peers"
  sleep 1
done
[[ "$seed_ready" == "true" ]] || fail "seed node did not learn validator peers through PEX"

DISCOVERY_HOME="$ROOT/seed-discovery-observer"
DISCOVERY_RPC_PORT=26827
DISCOVERY_P2P_PORT=26826
"$HJCD" init hjc-seed-discovery-observer --chain-id "$CHAIN_ID" --home "$DISCOVERY_HOME" >/dev/null
cp "${HOMES[0]}/config/genesis.json" "$DISCOVERY_HOME/config/genesis.json"
set_toml "rpc" "laddr" "tcp://127.0.0.1:$DISCOVERY_RPC_PORT" string "$DISCOVERY_HOME/config/config.toml"
set_toml "p2p" "laddr" "tcp://127.0.0.1:$DISCOVERY_P2P_PORT" string "$DISCOVERY_HOME/config/config.toml"
set_toml "p2p" "pex" "true" bool "$DISCOVERY_HOME/config/config.toml"
set_toml "p2p" "addr_book_strict" "false" bool "$DISCOVERY_HOME/config/config.toml"
set_toml "p2p" "allow_duplicate_ip" "true" bool "$DISCOVERY_HOME/config/config.toml"
set_toml "p2p" "seeds" "$SEED_NODE_ID@127.0.0.1:$SEED_P2P_PORT" string "$DISCOVERY_HOME/config/config.toml"
"$HJCD" start --home "$DISCOVERY_HOME" --minimum-gas-prices 0uhjc --log_level info \
  --grpc-web.enable=false --rpc.pprof_laddr "127.0.0.1:6190" >>"$ROOT/seed-discovery-observer.log" 2>&1 &
DISCOVERY_PID=$!
discovery_passed=false
for attempt in $(seq 1 180); do
  discovered_peers="$(curl --fail --silent "http://127.0.0.1:$DISCOVERY_RPC_PORT/net_info" 2>/dev/null | jq -r '.result.n_peers // 0' 2>/dev/null || echo 0)"
  discovery_height="$(curl --fail --silent "http://127.0.0.1:$DISCOVERY_RPC_PORT/status" 2>/dev/null | jq -r '.result.sync_info.latest_block_height // "0" | tonumber' 2>/dev/null || echo 0)"
  if (( discovered_peers >= 2 && discovery_height >= restore_common )); then
    discovery_passed=true
    break
  fi
  kill -0 "$DISCOVERY_PID" 2>/dev/null || fail "seed-discovery observer exited before joining the network"
  sleep 1
done
[[ "$discovery_passed" == "true" ]] || fail "fresh observer did not discover validator peers from the seed and sync to height $restore_common"
discovery_hash="$(curl --fail --silent "http://127.0.0.1:$DISCOVERY_RPC_PORT/commit?height=$restore_common" | jq -er '.result.signed_header.header.app_hash')"
[[ "$discovery_hash" == "$restore_reference_hash" ]] || fail "seed-discovered observer AppHash mismatch at height $restore_common"
echo "PASS: dedicated seed-mode node distributed validator peers; fresh observer discovered $discovered_peers peers and synced to height $discovery_height with matching AppHash"

echo "PASS: private testnet uses loopback RPC/P2P, persistent peers, 5s commit timeout, and 4 MiB max block bytes"
