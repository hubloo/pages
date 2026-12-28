package site

import "go.uber.org/fx"

// Module provides the Site of a config.Config.
var Module = fx.Module("site", fx.Provide(New))
