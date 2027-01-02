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

# Exercise staking and unbonding before snapshot recovery so the fifth node
# must recover live delegation and unbonding state, not only bank balances.
validator_operator_address="$("$HJCD" keys show validator --bech val -a --keyring-backend test --home "${HOMES[0]}")"
delegate_output="$("$HJCD" tx staking delegate "$validator_operator_address" 1000uhjc --from validator --keyring-backend test --chain-id "$CHAIN_ID" --node "tcp://127.0.0.1:${RPC_PORTS[1]}" --home "${HOMES[1]}" --fees 1uhjc --gas 200000 --broadcast-mode sync --yes --output json)"
test "$(jq -er '.code // 0' <<<"$delegate_output")" = "0" || fail "staking delegation broadcast failed"
delegate_hash="$(jq -er '.txhash' <<<"$delegate_output")"
for attempt in $(seq 1 90); do
  if curl --fail --silent "http://127.0.0.1:${RPC_PORTS[0]}/tx?hash=0x$delegate_hash&prove=true" >"$EVIDENCE/delegation-tx.json"; then
    [[ "$(jq -r '.result.tx_result.code // empty' "$EVIDENCE/delegation-tx.json")" == "0" ]] && break
  fi
  sleep 1
done
[[ "$(jq -r '.result.tx_result.code // empty' "$EVIDENCE/delegation-tx.json")" == "0" ]] || fail "staking delegation did not commit"
unbond_output="$("$HJCD" tx staking unbond "$validator_operator_address" 400uhjc --from validator --keyring-backend test --chain-id "$CHAIN_ID" --node "tcp://127.0.0.1:${RPC_PORTS[1]}" --home "${HOMES[1]}" --fees 1uhjc --gas 200000 --broadcast-mode sync --yes --output json)"
test "$(jq -er '.code // 0' <<<"$unbond_output")" = "0" || fail "staking unbonding broadcast failed"
unbond_hash="$(jq -er '.txhash' <<<"$unbond_output")"
for attempt in $(seq 1 90); do
  if curl --fail --silent "http://127.0.0.1:${RPC_PORTS[0]}/tx?hash=0x$unbond_hash&prove=true" >"$EVIDENCE/unbonding-tx.json"; then
    [[ "$(jq -r '.result.tx_result.code // empty' "$EVIDENCE/unbonding-tx.json")" == "0" ]] && break
  fi
  sleep 1
done
[[ "$(jq -r '.result.tx_result.code // empty' "$EVIDENCE/unbonding-tx.json")" == "0" ]] || fail "staking unbonding did not commit"
staking_state_height="$(jq -er '.result.height' "$EVIDENCE/unbonding-tx.json")"
"$HJCD" query staking delegation "${ADDRESSES[1]}" "$validator_operator_address" --height "$staking_state_height" --home "${HOMES[0]}" --node "tcp://127.0.0.1:${RPC_PORTS[0]}" --output json >"$EVIDENCE/delegation-source.json"
"$HJCD" query staking unbonding-delegations "${ADDRESSES[1]}" --height "$staking_state_height" --home "${HOMES[0]}" --node "tcp://127.0.0.1:${RPC_PORTS[0]}" --output json >"$EVIDENCE/unbonding-source.json"
jq -e '.delegation_response.balance.denom == "uhjc" and .delegation_response.balance.amount == "600"' "$EVIDENCE/delegation-source.json" >/dev/null || fail "expected 600 uhjc remaining delegated"
jq -e 'any(.unbonding_responses[]?.entries[]?; .balance == "400")' "$EVIDENCE/unbonding-source.json" >/dev/null || fail "expected 400 uhjc unbonding entry"
echo "PASS: 600 uhjc delegation and 400 uhjc unbonding committed before snapshot"

# Wait for periodic SDK snapshots, then state-sync a clean fifth home.
# Only genesis/configuration is copied; no source database is copied.
source_target_height=0
for attempt in $(seq 1 240); do
  if curl --fail --silent "http://127.0.0.1:${RPC_PORTS[0]}/status" >"$EVIDENCE/source-status-for-snapshot.json"; then
    source_target_height="$(jq -r '.result.sync_info.latest_block_height // "0"' "$EVIDENCE/source-status-for-snapshot.json")"
    if [[ "$source_target_height" =~ ^[0-9]+$ ]] && (( source_target_height >= 15 )); then break; fi
  fi
  sleep 1
done
(( source_target_height >= 15 )) || fail "source network did not reach height 15 for snapshot generation"

trust_height=5
curl --fail --silent "http://127.0.0.1:${RPC_PORTS[0]}/block?height=$trust_height" >"$EVIDENCE/trust-block.json" || fail "cannot fetch state-sync trust block"
trust_hash="$(jq -er '.result.block_id.hash' "$EVIDENCE/trust-block.json")"
[[ "$trust_hash" =~ ^[A-Fa-f0-9]{64}$ ]] || fail "invalid state-sync trust hash"
rpc_servers="http://127.0.0.1:${RPC_PORTS[0]},http://127.0.0.1:${RPC_PORTS[1]}"

fifth_home="$WORK_ROOT/node-4"
fifth_rpc=$((BASE_PORT + 40))
fifth_p2p=$((BASE_PORT + 41))
fifth_pprof=$((BASE_PORT + 42))
"$HJCD" init "hjc-stage4-state-sync-recovery" --chain-id "$CHAIN_ID" --home "$fifth_home" >"$WORK_ROOT/init-fifth.log" 2>&1
cp "${HOMES[0]}/config/genesis.json" "$fifth_home/config/genesis.json"
fifth_node_id="$("$HJCD" comet show-node-id --home "$fifth_home")"
[[ -n "$fifth_node_id" ]] || fail "fifth node ID missing"
for i in 0 1 2 3; do
  [[ "$fifth_node_id" != "${NODE_IDS[$i]}" ]] || fail "fifth node reused a source P2P identity"
done
fifth_cfg="$fifth_home/config/config.toml"
sed -i -E "s#^laddr = \"tcp://127.0.0.1:26657\"#laddr = \"tcp://127.0.0.1:$fifth_rpc\"#" "$fifth_cfg"
sed -i -E "s#^laddr = \"tcp://0.0.0.0:26656\"#laddr = \"tcp://0.0.0.0:$fifth_p2p\"#" "$fifth_cfg"
sed -i -E 's/^allow_duplicate_ip = false/allow_duplicate_ip = true/' "$fifth_cfg"
fifth_peers=""
for i in 0 1 2 3; do
  peer="${NODE_IDS[$i]}@127.0.0.1:${P2P_PORTS[$i]}"
  fifth_peers="${fifth_peers:+$fifth_peers,}$peer"
done
sed -i -E "s#^persistent_peers = \".*\"#persistent_peers = \"$fifth_peers\"#" "$fifth_cfg"
sed -i -E "/^\\[statesync\\]/,/^\\[/{s/^enable = false$/enable = true/;s#^rpc_servers = \".*\"#rpc_servers = \"$rpc_servers\"#;s/^trust_height = .*/trust_height = $trust_height/;s/^trust_hash = \".*\"/trust_hash = \"$trust_hash\"/}" "$fifth_cfg"
grep -F -A30 '[statesync]' "$fifth_cfg" >"$EVIDENCE/fifth-state-sync-config.txt"
grep -q '^enable = true$' "$EVIDENCE/fifth-state-sync-config.txt" || fail "state sync not enabled on fifth node"
grep -q "trust_height = $trust_height" "$EVIDENCE/fifth-state-sync-config.txt" || fail "fifth node trust height not configured"
grep -Fq "trust_hash = \"$trust_hash\"" "$EVIDENCE/fifth-state-sync-config.txt" || fail "fifth node trust hash not configured"

"$HJCD" start --home "$fifth_home" --minimum-gas-prices 0uhjc --rpc.pprof_laddr "127.0.0.1:$fifth_pprof" --state-sync.snapshot-interval 0 --state-sync.snapshot-keep-recent 2 >"$EVIDENCE/node-4-state-sync.log" 2>&1 &
fifth_pid=$!
PIDS+=( "$fifth_pid" )

# State sync must restore from a peer snapshot and catch up to the source.
fifth_height=0
for attempt in $(seq 1 300); do
  if ! kill -0 "$fifth_pid" 2>/dev/null; then
    cat "$EVIDENCE/node-4-state-sync.log" >&2
    fail "fifth node exited during state-sync recovery"
  fi
  if curl --fail --silent "http://127.0.0.1:$fifth_rpc/status" >"$EVIDENCE/status-4.json"; then
    fifth_height="$(jq -r '.result.sync_info.latest_block_height // "0"' "$EVIDENCE/status-4.json")"
    if [[ "$fifth_height" =~ ^[0-9]+$ ]] && (( fifth_height >= source_target_height )); then break; fi
  fi
  sleep 1
done
(( fifth_height >= source_target_height )) || {
  cat "$EVIDENCE/node-4-state-sync.log" >&2
  fail "fifth node did not state-sync and catch up to source height $source_target_height (height=$fifth_height)"
}
jq -e --arg chain "$CHAIN_ID" '.result.node_info.network == $chain' "$EVIDENCE/status-4.json" >/dev/null || fail "fifth node has wrong chain ID"

# Verify snapshot lifecycle events from retained source and recovery logs.
grep -Fq 'creating state snapshot' "$EVIDENCE/node-0.log" || fail "source log lacks snapshot creation event"
grep -Fq 'completed state snapshot' "$EVIDENCE/node-0.log" || fail "source log lacks completed snapshot event"
grep -Fq 'Discovered new snapshot' "$EVIDENCE/node-4-state-sync.log" || fail "recovery log lacks peer snapshot discovery"
grep -Fq 'Offering snapshot to ABCI app' "$EVIDENCE/node-4-state-sync.log" || fail "recovery log lacks snapshot offer"
grep -Fq 'Applied snapshot chunk to ABCI app' "$EVIDENCE/node-4-state-sync.log" || fail "recovery log lacks applied snapshot chunk"
grep -Fq 'Snapshot restored' "$EVIDENCE/node-4-state-sync.log" || fail "recovery log lacks snapshot restored event"

# CometBFT's console logger inserts ANSI reset sequences between key/value
# delimiters and values (for example connection=<ESC>[0msnapshot). Normalize
# color codes before asserting the local ABCI client evidence.
strip_ansi() {
  sed -E 's/\033\[[0-9;]*m//g' "$1"
}

# This daemon embeds the ABCI application through CometBFT's localClient;
# there is intentionally no separate TCP ABCI listener. Verify that fact in
# each retained daemon log and verify all externally exposed test listeners.
for i in 0 1 2 3; do
  strip_ansi "$EVIDENCE/node-$i.log" | grep -Fq 'connection=snapshot' || fail "node $i missing ABCI snapshot connection log"
  strip_ansi "$EVIDENCE/node-$i.log" | grep -Fq 'impl=localClient' || fail "node $i is not using in-process ABCI localClient"
done
strip_ansi "$EVIDENCE/node-4-state-sync.log" | grep -Fq 'connection=snapshot' || fail "fifth node missing ABCI snapshot connection log"
strip_ansi "$EVIDENCE/node-4-state-sync.log" | grep -Fq 'impl=localClient' || fail "fifth node is not using in-process ABCI localClient"

ss -ltnH >"$EVIDENCE/listening-tcp.txt"
for port in "${RPC_PORTS[@]}" "${P2P_PORTS[@]}" "$fifth_rpc" "$fifth_p2p"; do
  grep -Eq ":$port([[:space:]]|$)" "$EVIDENCE/listening-tcp.txt" || fail "expected TCP listener on port $port is missing"
done
if grep -Eq '[:.]26658([[:space:]]|$)' "$EVIDENCE/listening-tcp.txt"; then
  fail "unexpected standalone ABCI TCP listener on default port 26658"
fi

# Compare restored block identity, AppHash, balances, supply and validator set.
common_recovery_height="$fifth_height"
for i in 0 1 2 3; do
  curl --fail --silent "http://127.0.0.1:${RPC_PORTS[$i]}/status" >"$EVIDENCE/recovery-source-status-$i.json" || fail "source node $i unavailable during recovery comparison"
  h="$(jq -er '.result.sync_info.latest_block_height' "$EVIDENCE/recovery-source-status-$i.json")"
  if (( h < common_recovery_height )); then common_recovery_height="$h"; fi
done
(( common_recovery_height >= 15 )) || fail "recovery comparison height is below snapshot test target"
for i in 0 1 2 3; do
  curl --fail --silent "http://127.0.0.1:${RPC_PORTS[$i]}/block?height=$common_recovery_height" >"$EVIDENCE/recovery-block-source-$i.json" || fail "source node $i missing recovery comparison block"
  jq -r '.result.block_id.hash' "$EVIDENCE/recovery-block-source-$i.json" >>"$EVIDENCE/recovery-block-ids.txt"
  jq -r '.result.block.header.app_hash' "$EVIDENCE/recovery-block-source-$i.json" >>"$EVIDENCE/recovery-app-hashes.txt"
done
curl --fail --silent "http://127.0.0.1:$fifth_rpc/block?height=$common_recovery_height" >"$EVIDENCE/recovery-block-fifth.json" || fail "fifth node missing common recovery block"
jq -r '.result.block_id.hash' "$EVIDENCE/recovery-block-fifth.json" >>"$EVIDENCE/recovery-block-ids.txt"
jq -r '.result.block.header.app_hash' "$EVIDENCE/recovery-block-fifth.json" >>"$EVIDENCE/recovery-app-hashes.txt"
[[ "$(sort -u "$EVIDENCE/recovery-block-ids.txt" | wc -l)" -eq 1 ]] || fail "restored node block ID differs at height $common_recovery_height"
[[ "$(sort -u "$EVIDENCE/recovery-app-hashes.txt" | wc -l)" -eq 1 ]] || fail "restored node AppHash differs at height $common_recovery_height"

"$HJCD" query bank balances "${ADDRESSES[1]}" --height "$common_recovery_height" --home "$fifth_home" --node "tcp://127.0.0.1:$fifth_rpc" --output json >"$EVIDENCE/recovery-balances-fifth.json"
"$HJCD" query bank total-supply-of uhjc --height "$common_recovery_height" --home "$fifth_home" --node "tcp://127.0.0.1:$fifth_rpc" --output json >"$EVIDENCE/recovery-supply-fifth.json"
"$HJCD" query staking validators --height "$common_recovery_height" --home "$fifth_home" --node "tcp://127.0.0.1:$fifth_rpc" --output json >"$EVIDENCE/recovery-validators-fifth.json"
"$HJCD" query bank denom-metadata uhjc --height "$common_recovery_height" --home "$fifth_home" --node "tcp://127.0.0.1:$fifth_rpc" --output json >"$EVIDENCE/recovery-denom-metadata-fifth.json"
"$HJCD" query bank denom-metadata uhjc --height "$common_recovery_height" --home "${HOMES[0]}" --node "tcp://127.0.0.1:${RPC_PORTS[0]}" --output json >"$EVIDENCE/recovery-denom-metadata-source.json"
jq -e '.metadata.base == "uhjc" and .metadata.display == "HJC" and any(.metadata.denom_units[]; .denom == "HJC" and .exponent == 6)' "$EVIDENCE/recovery-denom-metadata-fifth.json" >/dev/null || fail "restored node denomination metadata or six-decimal precision is incorrect"
diff -u <(jq -S . "$EVIDENCE/recovery-denom-metadata-source.json") <(jq -S . "$EVIDENCE/recovery-denom-metadata-fifth.json") || fail "restored denomination metadata differs from source"
"$HJCD" query bank balances "${ADDRESSES[1]}" --height "$common_recovery_height" --home "${HOMES[0]}" --node "tcp://127.0.0.1:${RPC_PORTS[0]}" --output json >"$EVIDENCE/recovery-balances-source.json"
"$HJCD" query bank total-supply-of uhjc --height "$common_recovery_height" --home "${HOMES[0]}" --node "tcp://127.0.0.1:${RPC_PORTS[0]}" --output json >"$EVIDENCE/recovery-supply-source.json"
"$HJCD" query staking validators --height "$common_recovery_height" --home "${HOMES[0]}" --node "tcp://127.0.0.1:${RPC_PORTS[0]}" --output json >"$EVIDENCE/recovery-validators-source.json"
diff -u <(jq -S . "$EVIDENCE/recovery-balances-source.json") <(jq -S . "$EVIDENCE/recovery-balances-fifth.json") || fail "restored recipient balances differ from source"
diff -u <(jq -S . "$EVIDENCE/recovery-supply-source.json") <(jq -S . "$EVIDENCE/recovery-supply-fifth.json") || fail "restored total supply differs from source"
diff -u <(jq -S . "$EVIDENCE/recovery-validators-source.json") <(jq -S . "$EVIDENCE/recovery-validators-fifth.json") || fail "restored validator state differs from source"

"$HJCD" query staking delegation "${ADDRESSES[1]}" "$validator_operator_address" --height "$common_recovery_height" --home "$fifth_home" --node "tcp://127.0.0.1:$fifth_rpc" --output json >"$EVIDENCE/recovery-delegation-fifth.json"
"$HJCD" query staking unbonding-delegations "${ADDRESSES[1]}" --height "$common_recovery_height" --home "$fifth_home" --node "tcp://127.0.0.1:$fifth_rpc" --output json >"$EVIDENCE/recovery-unbonding-fifth.json"
"$HJCD" query staking delegation "${ADDRESSES[1]}" "$validator_operator_address" --height "$common_recovery_height" --home "${HOMES[0]}" --node "tcp://127.0.0.1:${RPC_PORTS[0]}" --output json >"$EVIDENCE/recovery-delegation-source.json"
"$HJCD" query staking unbonding-delegations "${ADDRESSES[1]}" --height "$common_recovery_height" --home "${HOMES[0]}" --node "tcp://127.0.0.1:${RPC_PORTS[0]}" --output json >"$EVIDENCE/recovery-unbonding-source.json"
diff -u <(jq -S . "$EVIDENCE/recovery-delegation-source.json") <(jq -S . "$EVIDENCE/recovery-delegation-fifth.json") || fail "restored delegation differs from source"
diff -u <(jq -S . "$EVIDENCE/recovery-unbonding-source.json") <(jq -S . "$EVIDENCE/recovery-unbonding-fifth.json") || fail "restored unbonding state differs from source"
jq -e '.delegation_response.balance.denom == "uhjc" and .delegation_response.balance.amount == "600"' "$EVIDENCE/recovery-delegation-fifth.json" >/dev/null || fail "recovered delegation amount is not 600 uhjc"
jq -e 'any(.unbonding_responses[]?.entries[]?; .balance == "400")' "$EVIDENCE/recovery-unbonding-fifth.json" >/dev/null || fail "recovered 400 uhjc unbonding entry missing"


cat >"$EVIDENCE/result.txt" <<EOF
PASS: four independent validator homes and unique validator/P2P keys
PASS: one shared genesis containing four gentxs
PASS: four nodes started with unique RPC/P2P ports and explicit persistent peers
PASS: all nodes report chain ID $CHAIN_ID and common block height $common_height
PASS: block IDs and AppHashes match at height $common_height
PASS: transfer $txhash committed and queried successfully on all four nodes
PASS: CometBFT state-sync restored a clean fifth node from a peer snapshot and caught up to the source network
PASS: restored block IDs and AppHashes match all four source validators at height $common_recovery_height
PASS: restored recipient balances, total supply and validator state match the source at height $common_recovery_height
PASS: restored 600 uhjc delegation and 400 uhjc unbonding state match the source
PASS: source snapshot creation/completion and peer discovery/offer/apply/restore lifecycle events present in retained logs
PASS: ABCI uses in-process localClient on all five nodes; no standalone TCP ABCI listener
PASS: all RPC/P2P listeners are present on distinct configured ports
PASS: restored fifth node denomination metadata confirms uhjc base, HJC display and exponent 6
PASS: retained evidence includes machine-readable state comparisons and all five node logs
EOF
cat "$EVIDENCE/result.txt"
s/\\x1B\\[[0-9;]*[[:alpha:]]//g' "$1"
}

# This daemon embeds the ABCI application through CometBFT's localClient;
# there is intentionally no separate TCP ABCI listener. Verify that fact in
# each retained daemon log and verify all externally exposed test listeners.
for i in 0 1 2 3; do
  strip_ansi "$EVIDENCE/node-$i.log" | grep -Fq 'connection=snapshot' || fail "node $i missing ABCI snapshot connection log"
  strip_ansi "$EVIDENCE/node-$i.log" | grep -Fq 'impl=localClient' || fail "node $i is not using in-process ABCI localClient"
done
strip_ansi "$EVIDENCE/node-4-state-sync.log" | grep -Fq 'connection=snapshot' || fail "fifth node missing ABCI snapshot connection log"
strip_ansi "$EVIDENCE/node-4-state-sync.log" | grep -Fq 'impl=localClient' || fail "fifth node is not using in-process ABCI localClient"
ss -ltnH >"$EVIDENCE/listening-tcp.txt"
for port in "${RPC_PORTS[@]}" "${P2P_PORTS[@]}" "$fifth_rpc" "$fifth_p2p"; do
  grep -Eq ":$port([[:space:]]|$)" "$EVIDENCE/listening-tcp.txt" || fail "expected TCP listener on port $port is missing"
done
if grep -Eq '[:.]26658([[:space:]]|$)' "$EVIDENCE/listening-tcp.txt"; then
  fail "unexpected standalone ABCI TCP listener on default port 26658"
fi

# Compare restored block identity, AppHash, balances, supply and validator set.
common_recovery_height="$fifth_height"
for i in 0 1 2 3; do
  curl --fail --silent "http://127.0.0.1:${RPC_PORTS[$i]}/status" >"$EVIDENCE/recovery-source-status-$i.json" || fail "source node $i unavailable during recovery comparison"
  h="$(jq -er '.result.sync_info.latest_block_height' "$EVIDENCE/recovery-source-status-$i.json")"
  if (( h < common_recovery_height )); then common_recovery_height="$h"; fi
done
(( common_recovery_height >= 15 )) || fail "recovery comparison height is below snapshot test target"
for i in 0 1 2 3; do
  curl --fail --silent "http://127.0.0.1:${RPC_PORTS[$i]}/block?height=$common_recovery_height" >"$EVIDENCE/recovery-block-source-$i.json" || fail "source node $i missing recovery comparison block"
  jq -r '.result.block_id.hash' "$EVIDENCE/recovery-block-source-$i.json" >>"$EVIDENCE/recovery-block-ids.txt"
  jq -r '.result.block.header.app_hash' "$EVIDENCE/recovery-block-source-$i.json" >>"$EVIDENCE/recovery-app-hashes.txt"
done
curl --fail --silent "http://127.0.0.1:$fifth_rpc/block?height=$common_recovery_height" >"$EVIDENCE/recovery-block-fifth.json" || fail "fifth node missing common recovery block"
jq -r '.result.block_id.hash' "$EVIDENCE/recovery-block-fifth.json" >>"$EVIDENCE/recovery-block-ids.txt"
jq -r '.result.block.header.app_hash' "$EVIDENCE/recovery-block-fifth.json" >>"$EVIDENCE/recovery-app-hashes.txt"
[[ "$(sort -u "$EVIDENCE/recovery-block-ids.txt" | wc -l)" -eq 1 ]] || fail "restored node block ID differs at height $common_recovery_height"
[[ "$(sort -u "$EVIDENCE/recovery-app-hashes.txt" | wc -l)" -eq 1 ]] || fail "restored node AppHash differs at height $common_recovery_height"

"$HJCD" query bank balances "${ADDRESSES[1]}" --height "$common_recovery_height" --home "$fifth_home" --node "tcp://127.0.0.1:$fifth_rpc" --output json >"$EVIDENCE/recovery-balances-fifth.json"
"$HJCD" query bank total-supply-of uhjc --height "$common_recovery_height" --home "$fifth_home" --node "tcp://127.0.0.1:$fifth_rpc" --output json >"$EVIDENCE/recovery-supply-fifth.json"
"$HJCD" query staking validators --height "$common_recovery_height" --home "$fifth_home" --node "tcp://127.0.0.1:$fifth_rpc" --output json >"$EVIDENCE/recovery-validators-fifth.json"
"$HJCD" query bank denom-metadata uhjc --height "$common_recovery_height" --home "$fifth_home" --node "tcp://127.0.0.1:$fifth_rpc" --output json >"$EVIDENCE/recovery-denom-metadata-fifth.json"
"$HJCD" query bank denom-metadata uhjc --height "$common_recovery_height" --home "${HOMES[0]}" --node "tcp://127.0.0.1:${RPC_PORTS[0]}" --output json >"$EVIDENCE/recovery-denom-metadata-source.json"
jq -e '.metadata.base == "uhjc" and .metadata.display == "HJC" and any(.metadata.denom_units[]; .denom == "HJC" and .exponent == 6)' "$EVIDENCE/recovery-denom-metadata-fifth.json" >/dev/null || fail "restored node denomination metadata or six-decimal precision is incorrect"
diff -u <(jq -S . "$EVIDENCE/recovery-denom-metadata-source.json") <(jq -S . "$EVIDENCE/recovery-denom-metadata-fifth.json") || fail "restored denomination metadata differs from source"
"$HJCD" query bank balances "${ADDRESSES[1]}" --height "$common_recovery_height" --home "${HOMES[0]}" --node "tcp://127.0.0.1:${RPC_PORTS[0]}" --output json >"$EVIDENCE/recovery-balances-source.json"
"$HJCD" query bank total-supply-of uhjc --height "$common_recovery_height" --home "${HOMES[0]}" --node "tcp://127.0.0.1:${RPC_PORTS[0]}" --output json >"$EVIDENCE/recovery-supply-source.json"
"$HJCD" query staking validators --height "$common_recovery_height" --home "${HOMES[0]}" --node "tcp://127.0.0.1:${RPC_PORTS[0]}" --output json >"$EVIDENCE/recovery-validators-source.json"
diff -u <(jq -S . "$EVIDENCE/recovery-balances-source.json") <(jq -S . "$EVIDENCE/recovery-balances-fifth.json") || fail "restored recipient balances differ from source"
diff -u <(jq -S . "$EVIDENCE/recovery-supply-source.json") <(jq -S . "$EVIDENCE/recovery-supply-fifth.json") || fail "restored total supply differs from source"
diff -u <(jq -S . "$EVIDENCE/recovery-validators-source.json") <(jq -S . "$EVIDENCE/recovery-validators-fifth.json") || fail "restored validator state differs from source"

"$HJCD" query staking delegation "${ADDRESSES[1]}" "$validator_operator_address" --height "$common_recovery_height" --home "$fifth_home" --node "tcp://127.0.0.1:$fifth_rpc" --output json >"$EVIDENCE/recovery-delegation-fifth.json"
"$HJCD" query staking unbonding-delegations "${ADDRESSES[1]}" --height "$common_recovery_height" --home "$fifth_home" --node "tcp://127.0.0.1:$fifth_rpc" --output json >"$EVIDENCE/recovery-unbonding-fifth.json"
"$HJCD" query staking delegation "${ADDRESSES[1]}" "$validator_operator_address" --height "$common_recovery_height" --home "${HOMES[0]}" --node "tcp://127.0.0.1:${RPC_PORTS[0]}" --output json >"$EVIDENCE/recovery-delegation-source.json"
"$HJCD" query staking unbonding-delegations "${ADDRESSES[1]}" --height "$common_recovery_height" --home "${HOMES[0]}" --node "tcp://127.0.0.1:${RPC_PORTS[0]}" --output json >"$EVIDENCE/recovery-unbonding-source.json"
diff -u <(jq -S . "$EVIDENCE/recovery-delegation-source.json") <(jq -S . "$EVIDENCE/recovery-delegation-fifth.json") || fail "restored delegation differs from source"
diff -u <(jq -S . "$EVIDENCE/recovery-unbonding-source.json") <(jq -S . "$EVIDENCE/recovery-unbonding-fifth.json") || fail "restored unbonding state differs from source"
jq -e '.delegation_response.balance.denom == "uhjc" and .delegation_response.balance.amount == "600"' "$EVIDENCE/recovery-delegation-fifth.json" >/dev/null || fail "recovered delegation amount is not 600 uhjc"
jq -e 'any(.unbonding_responses[]?.entries[]?; .balance == "400")' "$EVIDENCE/recovery-unbonding-fifth.json" >/dev/null || fail "recovered 400 uhjc unbonding entry missing"


cat >"$EVIDENCE/result.txt" <<EOF
PASS: four independent validator homes and unique validator/P2P keys
PASS: one shared genesis containing four gentxs
PASS: four nodes started with unique RPC/P2P ports and explicit persistent peers
PASS: all nodes report chain ID $CHAIN_ID and common block height $common_height
PASS: block IDs and AppHashes match at height $common_height
PASS: transfer $txhash committed and queried successfully on all four nodes
PASS: CometBFT state-sync restored a clean fifth node from a peer snapshot and caught up to the source network
PASS: restored block IDs and AppHashes match all four source validators at height $common_recovery_height
PASS: restored recipient balances, total supply and validator state match the source at height $common_recovery_height
PASS: restored 600 uhjc delegation and 400 uhjc unbonding state match the source
PASS: source snapshot creation/completion and peer discovery/offer/apply/restore lifecycle events present in retained logs
PASS: ABCI uses in-process localClient on all five nodes; no standalone TCP ABCI listener
PASS: all RPC/P2P listeners are present on distinct configured ports
PASS: restored fifth node denomination metadata confirms uhjc base, HJC display and exponent 6
PASS: retained evidence includes machine-readable state comparisons and all five node logs
EOF
cat "$EVIDENCE/result.txt"
