#!/bin/bash

# Sets up DBE (distributed broadcast encryption) in a Fabric test network, so that the network can request views
# with end-to-end confidentiality using DBE (`fabric-cli interop --e2e-confidentiality=dbe ...`).
# - Generates and validates the DBE init request, then, for each org (participant) in turn, generates and validates
#   its DBE update request.
# - Prerequisites: the network is running and initialized (`fabric-cli configure all ...`), and each org's IIN agent
#   wallet identity exists (as created when the IIN agents are set up).
# - Run from the fabric-cli folder: ./scripts/dbe_init.sh <num-participants> [<network-id>]

set -e

SCRIPT_PATH=$(dirname $(realpath "$0"))
USAGE="Usage: dbe_init.sh <num-participants> [<network-id> (default: network1)]"
if [ $# -eq 0 ];
then
    echo "No arguments supplied. Need non-zero participant count."
    echo $USAGE
    exit 1
fi
if ! [[ "$1" =~ ^[0-9]+$ ]] || [ $1 -le 0 ];
then
    echo "Invalid participant count "$1". Must be greater than 0."
    echo $USAGE
    exit 1
fi
NETWORK=${2:-network1}

echo "Generating DBE Init Request"
./bin/fabric-cli configure dbe init --target-network=${NETWORK} --seed="seed123"
echo "Generating DBE Init Request.......DONE"
echo "Validating DBE Init Request"
./bin/fabric-cli configure dbe validate --init --target-network=${NETWORK}
echo "Validating DBE Init Request.......DONE"
for count in $(seq 1 $1);
do
    IIN_AGENT_ID=$SCRIPT_PATH/../../../../tests/network-setups/fabric/shared/${NETWORK}/peerOrganizations/org$count.${NETWORK}.com/wallet-iin-agent/iin-agent.id
    if [ ! -f "$IIN_AGENT_ID" ];
    then
        echo "IIN agent wallet ID for org "$count" not found at "$IIN_AGENT_ID". Set up the IIN agents first."
        exit 1
    fi
    echo "Copying iin-agent wallet ID for org "$count" to fabric-cli wallet"
    cp $IIN_AGENT_ID $SCRIPT_PATH/../src/wallet-${NETWORK}/
    echo "Generating DBE Update Request for participant "$count
    ./bin/fabric-cli configure dbe update --target-network=${NETWORK} --entity-id=${count} --org=Org${count}MSP --user=iin-agent
    echo "Generating DBE Update Request for participant "$count".......DONE"
    echo "Validating DBE Update Request for participant "$count
    ./bin/fabric-cli configure dbe validate --update --target-network=${NETWORK} --org=Org${count}MSP
    echo "Validating DBE Update Request for participant "$count".......DONE"
done
