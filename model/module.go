package model

// Module 结构体用于表示一个模块的信息，包括名称、版本、路径、包管理器以及依赖项
type Module struct {
	ModuleName     string           `json:"module_name"`            // 模块的名称
	ModuleVersion  string           `json:"module_version"`         // 模块的版本
	ModulePath     string           `json:"module_path"`            // 模块的路径
	PackageManager string           `json:"package_manager"`        // 使用的包管理器，例如 npm, maven 等
	Dependencies   []DependencyItem `json:"dependencies,omitempty"` // 模块的依赖项列表，如果为空则在 JSON 中省略
}

// String 返回模块的字符串表示，格式为 "[包管理器]模块名称@模块版本"
func (m Module) String() string {
	var s = "[" + m.PackageManager + "]" + m.ModuleName
	if m.ModuleVersion != "" {
		s += "@" + m.ModuleVersion
	}
	return s
}

// IsZero 判断模块是否为空，即没有依赖项、名称和版本都为空
func (m Module) IsZero() bool {
	return len(m.Dependencies) == 0 && m.ModuleName == "" && m.ModuleVersion == ""
}

// ComponentList 返回模块中所有的组件列表，包含所有直接和间接的依赖项
// 合并组件时，如果组件为直接依赖，IsDirectDependency 保持为 true
// 并记录依赖此组件的模块名称
func (m Module) ComponentList() []Component {
	// 使用 map 去重，但需要保留 IsDirectDependency 信息
	// 当组件为直接依赖时，即使它在其他地方是间接依赖，也应标记为直接依赖
	estimatedSize := estimateComponentCount(m.Dependencies)
	componentMap := make(map[string]Component, estimatedSize)
	collectComponents(m.Dependencies, componentMap, m.ModuleName)

	// 将 map 的值转换为切片
	result := make([]Component, 0, len(componentMap))
	for _, comp := range componentMap {
		result = append(result, comp)
	}
	return result
}

// estimateComponentCount 预估组件数量
func estimateComponentCount(deps []DependencyItem) int {
	count := len(deps)
	for _, dep := range deps {
		count += estimateComponentCount(dep.Dependencies)
	}
	return count
}

// collectComponents 是一个辅助函数，用于递归遍历依赖项并收集所有的组件
// 合并组件时，如果组件为直接依赖，IsDirectDependency 保持为 true
// 并记录依赖此组件的模块名称
func collectComponents(deps []DependencyItem, cm map[string]Component, moduleName string) {
	for _, dep := range deps {
		// 生成组件的唯一键（名称 + 版本）
		key := dep.Component.CompName + ":" + dep.Component.CompVersion

		// 如果组件已存在，优先保留直接依赖的组件，并合并模块列表
		if existing, exists := cm[key]; exists {
			// 如果当前组件是直接依赖，且已有组件是间接依赖，则替换
			if dep.Component.IsDirectDependency && !existing.IsDirectDependency {
				// 复制模块列表
				moduleList := make([]string, 0, len(existing.DependentModules))
				moduleList = append(moduleList, existing.DependentModules...)
				// 添加当前模块
				moduleList = append(moduleList, moduleName)
				// 去重模块列表
				moduleList = distinctModules(moduleList)
				// 设置到新组件
				dep.Component.DependentModules = moduleList
				cm[key] = dep.Component
			} else {
				// 否则合并模块列表
				moduleList := make([]string, 0, len(existing.DependentModules)+1)
				moduleList = append(moduleList, existing.DependentModules...)
				moduleList = append(moduleList, moduleName)
				// 去重模块列表
				moduleList = distinctModules(moduleList)
				// 更新模块列表
				existing.DependentModules = moduleList
				// 如果当前是直接依赖，更新标识
				if dep.Component.IsDirectDependency && !existing.IsDirectDependency {
					existing.IsDirectDependency = true
				}
				cm[key] = existing
			}
		} else {
			// 新组件，直接添加并记录模块名称
			dep.Component.DependentModules = []string{moduleName}
			cm[key] = dep.Component
		}

		// 递归处理该组件的依赖项
		collectComponents(dep.Dependencies, cm, moduleName)
	}
}

// distinctModules 对模块列表去重
func distinctModules(modules []string) []string {
	seen := make(map[string]struct{})
	result := make([]string, 0, len(modules))
	for _, mod := range modules {
		if mod == "" {
			continue
		}
		if _, exists := seen[mod]; !exists {
			seen[mod] = struct{}{}
			result = append(result, mod)
		}
	}
	return result
}
