#!/bin/bash

##############################################
# Usage:
#   ./add_peers.sh add <start> <end>     # Add peer to nodes <start> to <end> (inclusive)
#   ./add_peers.sh add <number>          # Add peer to node <number>
#
#   ./add_peers.sh check <start> <end>   # Check peers of nodes <start> to <end> (inclusive)
#   ./add_peers.sh check <number>        # Check peers of node <number>
##############################################
PEER_ENODE=''

BASE_HTTP_PORT=10500

add_peer() {
    i=$1
    HTTP_PORT=$((BASE_HTTP_PORT + i))
    curl -s -X POST http://localhost:$HTTP_PORT \
        -H "Content-Type: application/json" \
        --data "{\"jsonrpc\":\"2.0\",\"method\":\"admin_addPeer\",\"params\":[\"$PEER_ENODE\"],\"id\":1}" \
        && echo " => Sent addPeer to node $i (port $HTTP_PORT)"
}

check_peers() {
    i=$1
    HTTP_PORT=$((BASE_HTTP_PORT + i))
    result=$(curl -s -X POST http://localhost:$HTTP_PORT \
        -H "Content-Type: application/json" \
        --data '{"jsonrpc":"2.0","method":"admin_peers","params":[],"id":1}')

    count=$(echo "$result" | grep -o '"enode":' | wc -l)
    echo "Node $i (port $HTTP_PORT) has $count peer(s)"
}

if [[ "$1" != "add" && "$1" != "check" ]]; then
    echo "Usage:"
    echo "  ./add_peers.sh add <start> <end>     # Add peer to nodes"
    echo "  ./add_peers.sh check <start> <end>   # Check peers of nodes"
    echo "  ./add_peers.sh add <number>          # Add peer to one node"
    echo "  ./add_peers.sh check <number>        # Check peers of one node"
    exit 1
fi

COMMAND=$1
START=$2
END=$3

if [[ -n "$START" && -n "$END" ]]; then
    for ((i=START; i<=END; i++)); do
        if [[ "$COMMAND" == "add" ]]; then
            add_peer "$i"
        else
            check_peers "$i"
        fi
    done
elif [[ -n "$START" ]]; then
    if [[ "$COMMAND" == "add" ]]; then
        add_peer "$START"
    else
        check_peers "$START"
    fi
else
    echo "Invalid usage."
    exit 1
fi