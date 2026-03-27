package permissions

type DeclaredPermission struct {
	PermissionCode string
	PermissionName string
	PermissionType string
	ResourceCode   string
	GroupCode      string
	Description    string
}

func DeclaredPermissions() []DeclaredPermission {
	return []DeclaredPermission{
		{
			PermissionCode: "permission_hub:read",
			PermissionName: "查看权限中台",
			PermissionType: "READ",
			ResourceCode:   "permission_hub",
			GroupCode:      "SYSTEM",
			Description:    "查看权限中台资源台账与策略信息",
		},
		{
			PermissionCode: "permission_hub:write",
			PermissionName: "管理权限中台",
			PermissionType: "WRITE",
			ResourceCode:   "permission_hub",
			GroupCode:      "SYSTEM",
			Description:    "编辑权限策略、批量配置权限策略",
		},
		{
			PermissionCode: "permission_hub:sync",
			PermissionName: "同步权限资源",
			PermissionType: "WRITE",
			ResourceCode:   "permission_hub",
			GroupCode:      "SYSTEM",
			Description:    "执行路由资源扫描与权限字典同步",
		},
	}
}
