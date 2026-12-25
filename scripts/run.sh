#!/bin/bash
# Start three fake laptops. Ctrl-C to stop all
# Run from the project folder:  ./scripts/run.sh

go build -o p2p-sync . || exit 1             # stop here if the build fails
mkdir -p lab/A lab/B lab/C                   # create only if missing

trap 'kill 0' EXIT                           # when this script stops, stop all 3 fake laptops

./p2p-sync serve -id A -dir lab/A -port 9001 &
./p2p-sync serve -id B -dir lab/B -port 9002 &
./p2p-sync serve -id C -dir lab/C -port 9003 &

wait                                         # keep running until Ctrl-C