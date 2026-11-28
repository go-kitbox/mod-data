package mod_data

type IModItem struct {
}

type IMod struct {
}

type IUserMod interface {
	Create(u IMod) (IMod, error)                    // 创建
	Init(u IMod, ms any) (IMod, error)              // 数据初始化(读取数据库数据)
	SaveDb(u IMod, ms any) (IMod, any, bool, error) // 定时存盘 每5秒钟
	SaveLogs()                                      // 定时存日志
	Login(u IMod) (IMod, error)                     // 登录刷新
	Logout(u IMod) (IMod, error)                    // 退出刷新
	AppFront(u IMod) (IMod, error)                  // App激活/切前台 刷新
	AppBackground(u IMod) (IMod, error)             // App切走/切后台 刷新
	Minutes(u IMod) (IMod, error)                   // 每17分钟调一次 刷新
	Daily(u IMod) (IMod, error)                     // 零点刷新
}
