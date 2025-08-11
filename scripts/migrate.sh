#!/bin/bash

if [ -f .env ]; then
    source .env
fi

cd db/schema
goose postgres $DATABASE_URL up
