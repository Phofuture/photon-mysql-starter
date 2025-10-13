package mysqlStarter

import (
	"github.com/Phofuture/photon-core-starter/core"
	"github.com/Phofuture/photon-mysql-starter/mysql"
)

func init() {
	core.RegisterAddModule(mysql.Start)
}
