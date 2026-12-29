package seeders

import "errors"

var errRefusingDefaultPassword = errors.New("refusing to seed an administrator with the default password in production; set SEED_ADMIN_PASSWORD")
