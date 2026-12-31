#!/bin/sh
# Create the development settings in .schk/ in the working directory.
# What already exists keeps its content and permissions.
set -eu

[ -d .schk ] || mkdir -m 0700 .schk
if [ ! -e .schk/config.json ]; then
	umask 077
	printf '{}\n' >.schk/config.json
fi
