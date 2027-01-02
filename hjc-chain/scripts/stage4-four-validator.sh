#!/usr/bin/env bash
set -Eeuo pipefail

HJCD="${1:?usage: stage4-four-validator.sh /path/to/hjcd /path/to/evidence-dir}"
EVIDENCE="${2:?usage: stage4-four-validator.sh /path/to/hjcd /path/to/evidence-dir}"
CHAIN_ID="hjc-stage4-local-1"
BASE_PORT=27600
mkdir -p "$EVIDENCE"
WORK_ROOT="${EVIDENCE}.private"
mkdir -p "$WORK_ROOT"
declare -a HOMES PIDS NODE_IDS ADDRESSES RPC_PORTS P2P_PORTS
cleanup() {
  local rc=$?
  for pid in "${PIDS[@]:-}"; do
    if [[ -n "$pid" ]] && kill -0 "$pid" 2>/dev/null; then
      kill -TERM "$pid" 2>/dev/null || true
    fi
  done
  for pid in "${PIDS[@]:-}"; do
    if [[ -n "$pid" ]]; then wait "$pid" 2>/dev/null || true; fi
  done
  rm -rf "$WORK_ROOT"
  echo "four-validator harness exit=$rc evidence=$EVIDENCE"
}
trap cleanup EXIT
fail() { echo "FAIL: $*" >&2; exit 1; }

for i in 0 1 2 3; do
  home="$WORK_ROOT/node-$i"
  HOMES[$i]="$home"
  RPC_PORTS[$i]=$((BASE_PORT + i * 10))
  P2P_PORTS[$i]=$((BASE_PORT + i * 10 + 1))
  mkdir -p "$home"
  "$HJCD" init "hjc-stage4-validator-$i" --chain-id "$CHAIN_ID" --home "$home" >"$WORK_ROOT/init-$i.log" 2>&1
  "$HJCD" keys add validator --keyring-backend test --home "$home" >"$WORK_ROOT/key-$i.log" 2>&1
  ADDRESSES[$i]="$("$HJCD" keys show validator -a --keyring-backend test --home "$home")"
  NODE_IDS[$i]="$("$HJCD" comet show-node-id --home "$home")"
  [[ -n "${ADDRESSES[$i]}" && -n "${NODE_IDS[$i]}" ]] || fail "node $i key or node ID missing"
  if (( i > 0 )); then
    for prior in $(seq 0 $((i - 1))); do
      [[ "${NODE_IDS[$prior]}" != "${NODE_IDS[$i]}" ]] || fail "duplicate CometBFT node ID"
    done
  fi
  echo "Prepared node $i: account=${ADDRESSES[$i]} node_id=${NODE_IDS[$i]}"
done

# Create the common genesis account set in node 0, then use that same
# account-bearing genesis to create each independently signed gentx.
for i in 0 1 2 3; do
  "$HJCD" genesis add-genesis-account "${ADDRESSES[$i]}" 10000000uhjc --home "${HOMES[0]}"
done
for i in 1 2 3; do
  cp "${HOMES[0]}/config/genesis.json" "${HOMES[$i]}/config/genesis.json"
done

for i in 0 1 2 3; do
  "$HJCD" genesis gentx validator 1000000uhjc --chain-id "$CHAIN_ID" --keyring-backend test --home "${HOMES[$i]}" --moniker "hjc-stage4-validator-$i" >"$WORK_ROOT/gentx-$i.log" 2>&1
  gentx="$(find "${HOMES[$i]}/config/gentx" -maxdepth 1 -type f -name 'gentx-*.json' -print -quit)"
  [[ -s "$gentx" ]] || fail "node $i did not produce a gentx"
  if [[ "$i" -ne 0 ]]; then cp "$gentx" "${HOMES[0]}/config/gentx/"; fi
done
"$HJCD" genesis collect-gentxs --home "${HOMES[0]}" >"$EVIDENCE/collect-gentxs.log" 2>&1
jq -e --arg chain "$CHAIN_ID" '
  .chain_id == $chain and
  (.app_state.genutil.gen_txs | length) == 4 and
  .app_state.staking.params.bond_denom == "uhjc" and
  .app_state.mint.params.max_supply == "21000000000000"
' "${HOMES[0]}/config/genesis.json" >/dev/null || fail "common genesis validation failed"
for i in 1 2 3; do cp "${HOMES[0]}/config/genesis.json" "${HOMES[$i]}/config/genesis.json"; done
sha256sum "${HOMES[0]}/config/genesis.json" | tee "$EVIDENCE/genesis.sha256"

# Give each node unique RPC/P2P listeners and explicit persistent peers.
for i in 0 1 2 3; do
  cfg="${HOMES[$i]}/config/config.toml"
  rpc="${RPC_PORTS[$i]}"
  p2p="${P2P_PORTS[$i]}"
  sed -i -E "s#^laddr = \"tcp://127.0.0.1:26657\"#laddr = \"tcp://127.0.0.1:$rpc\"#" "$cfg"
  sed -i -E "s#^laddr = \"tcp://0.0.0.0:26656\"#laddr = \"tcp://0.0.0.0:$p2p\"#" "$cfg"
  sed -i -E 's/^allow_duplicate_ip = false/allow_duplicate_ip = true/' "$cfg"
  peers=""
  for j in 0 1 2 3; do
    if [[ "$j" -ne "$i" ]]; then
      peer="${NODE_IDS[$j]}@127.0.0.1:${P2P_PORTS[$j]}"
      peers="${peers:+$peers,}$peer"
    fi
  done
  sed -i -E "s#^persistent_peers = \".*\"#persistent_peers = \"$peers\"#" "$cfg"
  grep -q "laddr = \"tcp://127.0.0.1:$rpc\"" "$cfg" || fail "RPC port not configured for node $i"
  grep -q "laddr = \"tcp://0.0.0.0:$p2p\"" "$cfg" || fail "P2P port not configured for node $i"
  grep -q "persistent_peers = \"$peers\"" "$cfg" || fail "persistent peers not configured for node $i"
done

# Verify all node homes retain different consensus and P2P private keys.
for keyfile in priv_validator_key.json node_key.json; do
  hashes=""
  for i in 0 1 2 3; do
    file="${HOMES[$i]}/config/$keyfile"
    [[ -s "$file" ]] || fail "missing $keyfile for node $i"
    hashes+=$(sha256sum "$file" | awk '{print $1}')$'\n'
  done
  [[ "$(printf '%s' "$hashes" | sort -u | wc -l)" -eq 4 ]] || fail "$keyfile reused between validators"
done

for i in 0 1 2 3; do
  pprof_port=$((BASE_PORT + i * 10 + 2))
  "$HJCD" start --home "${HOMES[$i]}" --minimum-gas-prices 0uhjc --rpc.pprof_laddr "127.0.0.1:$pprof_port" --state-sync.snapshot-interval 5 --state-sync.snapshot-keep-recent 2 >"$EVIDENCE/node-$i.log" 2>&1 &
  PIDS[$i]=$!
done

for i in 0 1 2 3; do
  rpc="${RPC_PORTS[$i]}"
  ok=0
  for attempt in $(seq 1 180); do
    if ! kill -0 "${PIDS[$i]}" 2>/dev/null; then
      cat "$EVIDENCE/node-$i.log" >&2
      fail "node $i exited during startup"
    fi
    if curl --fail --silent "http://127.0.0.1:$rpc/status" >"$EVIDENCE/status-$i.json"; then
      height="$(jq -r '.result.sync_info.latest_block_height // "0"' "$EVIDENCE/status-$i.json")"
      if [[ "$height" =~ ^[0-9]+$ ]] && (( height >= 3 )); then ok=1; break; fi
    fi
    sleep 1
  done
  [[ "$ok" -eq 1 ]] || fail "node $i did not reach height 3"
  jq -e --arg chain "$CHAIN_ID" '.result.node_info.network == $chain' "$EVIDENCE/status-$i.json" >/dev/null || fail "node $i has wrong chain ID"
done

# Require a shared committed height and identical block ID/AppHash on all nodes.
common_height=0
for i in 0 1 2 3; do
  h="$(jq -r '.result.sync_info.latest_block_height' "$EVIDENCE/status-$i.json")"
  if (( common_height == 0 || h < common_height )); then common_height="$h"; fi
done
for i in 0 1 2 3; do
  rpc="${RPC_PORTS[$i]}"
  curl --fail --silent "http://127.0.0.1:$rpc/block?height=$common_height" >"$EVIDENCE/block-$i.json" || fail "node $i missing common block"
  jq -e --arg chain "$CHAIN_ID" '.result.block.header.chain_id == $chain' "$EVIDENCE/block-$i.json" >/dev/null
  jq -r '.result.block_id.hash' "$EVIDENCE/block-$i.json" >>"$EVIDENCE/block-ids.txt"
  jq -r '.result.block.header.app_hash' "$EVIDENCE/block-$i.json" >>"$EVIDENCE/app-hashes.txt"
done
[[ "$(sort -u "$EVIDENCE/block-ids.txt" | wc -l)" -eq 1 ]] || fail "block IDs differ at common height $common_height"
[[ "$(sort -u "$EVIDENCE/app-hashes.txt" | wc -l)" -eq 1 ]] || fail "AppHashes differ at common height $common_height"

# Record recipient balances at the shared height before submitting.
declare -a BALANCES_BEFORE
for i in 0 1 2 3; do
  rpc="${RPC_PORTS[$i]}"
  "$HJCD" query bank balances "${ADDRESSES[1]}" --height "$common_height" --home "${HOMES[$i]}" --node "tcp://127.0.0.1:$rpc" --output json >"$EVIDENCE/balances-before-$i.json"
  BALANCES_BEFORE[$i]="$(jq -er '[.balances[]? | select(.denom == "uhjc") | .amount | tonumber] | add // 0' "$EVIDENCE/balances-before-$i.json")"
done

# Submit one real transfer and require the same successful committed result
# and recipient balance from each independent RPC endpoint.
txout="$("$HJCD" tx bank send "${ADDRESSES[0]}" "${ADDRESSES[1]}" 1234uhjc --from validator --keyring-backend test --chain-id "$CHAIN_ID" --node "tcp://127.0.0.1:${RPC_PORTS[0]}" --home "${HOMES[0]}" --fees 1uhjc --gas 200000 --broadcast-mode sync --yes --output json)"
printf '%s\n' "$txout" >"$EVIDENCE/transfer.json"
txhash="$(jq -er '.txhash' "$EVIDENCE/transfer.json")"
for i in 0 1 2 3; do
  rpc="${RPC_PORTS[$i]}"
  found=0
  for attempt in $(seq 1 90); do
    if curl --fail --silent "http://127.0.0.1:$rpc/tx?hash=0x$txhash&prove=true" >"$EVIDENCE/tx-$i.json"; then
      code="$(jq -r '.result.tx_result.code // empty' "$EVIDENCE/tx-$i.json")"
      if [[ "$code" =~ ^[0-9]+$ ]]; then
        [[ "$code" == "0" ]] || fail "node $i reports failed transfer"
        found=1
        break
      fi
    fi
    sleep 1
  done
  [[ "$found" -eq 1 ]] || fail "node $i did not index committed transfer"
  tx_height="$(jq -er '.result.height' "$EVIDENCE/tx-$i.json")"
  "$HJCD" query bank balances "${ADDRESSES[1]}" --height "$tx_height" --home "${HOMES[$i]}" --node "tcp://127.0.0.1:$rpc" --output json >"$EVIDENCE/balances-$i.json"
  expected="$((BALANCES_BEFORE[$i] + 1234))"
  jq -e --argjson expected "$expected" '([.balances[]? | select(.denom == "uhjc") | .amount | tonumber] | add // 0) == $expected' "$EVIDENCE/balances-$i.json" >/dev/null || fail "recipient balance did not increase by 1234 uhjc on node $i"
done

cat >"$EVIDENCE/result.txt" <<EOF
PASS: four independent validator homes and unique validator/P2P keys
PASS: one shared genesis containing four gentxs
PASS: four nodes started with unique RPC/P2P ports and explicit persistent peers
PASS: all nodes report chain ID $CHAIN_ID and common block height $common_height
PASS: block IDs and AppHashes match at height $common_height
PASS: transfer $txhash committed and queried successfully on all four nodes
NOT VERIFIED: actual CometBFT snapshot creation and clean fifth-node state-sync recovery
EOF
cat "$EVIDENCE/result.txt"
