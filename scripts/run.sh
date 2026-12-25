#!/bin/bash
# Start three fake laptops. Ctrl-C to stop all
# Run from the project folder:  ./scripts/run.sh

go build -o p2p-sync . || exit 1             # stop here if the build fails
mkdir -p fake-laptops/A fake-laptops/B fake-laptops/C                   # create only if missing

trap 'kill 0' EXIT                           # when this script stops, stop all 3 fake laptops

./p2p-sync serve -id A -dir fake-laptops/A -port 9001 &
./p2p-sync serve -id B -dir fake-laptops/B -port 9002 &
./p2p-sync serve -id C -dir fake-laptops/C -port 9003 &

wait                                         # keep running until Ctrl-C