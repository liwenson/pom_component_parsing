package utils

import "github.com/liwenson/pom_component_parsing/model"

// StringPtr 返回一个指向给定字符串的指针。
// 参数 a: 一个字符串。
// 返回值: 字符串 a 的指针。
func StringPtr(a string) *string {
	return &a
}

// KeysOfMap 获取映射 (map) 中所有的键，并以切片的形式返回。
// 参数 m: 一个 map 类型的变量，其中 K 是键的类型，V 是值的类型。
// 返回值: 一个包含 map 中所有键的切片。
func KeysOfMap[K comparable, V any](m map[K]V) []K {
	// 创建一个切片 r 用来存储所有的键，初始容量设置为 map 的长度，以优化性能
	var r = make([]K, 0, len(m))
	// 遍历 map 中的每一个键，将其添加到切片 r 中
	for k := range m {
		r = append(r, k)
	}
	// 返回包含所有键的切片
	return r
}

// DistinctSlice 返回一个去重后的切片。
// 参数 input: 一个切片，其中的元素类型为 T。
// 返回值: 一个去重后的切片，包含了原切片中不重复的元素。
func DistinctSlice[T comparable](input []T) []T {
	// 如果输入的切片为 nil，直接返回 nil
	if input == nil {
		return nil
	}
	// 对于小切片，使用简单的线性扫描避免 map 开销
	if len(input) <= 10 {
		return distinctSliceLinear(input)
	}
	// 创建一个切片 r，用来存储去重后的结果
	r := make([]T, 0, len(input))
	// 创建一个 map 来存储元素，确保每个元素唯一
	m := make(map[T]struct{}, len(input))
	// 遍历输入切片中的每个元素
	for _, i := range input {
		// 如果元素已存在于 map 中，跳过
		if _, ok := m[i]; ok {
			continue
		}
		// 如果元素不在 map 中，加入 map 并添加到结果切片 r 中
		m[i] = struct{}{}
		r = append(r, i)
	}
	// 返回去重后的切片
	return r
}

// distinctSliceLinear 对小切片使用线性扫描去重
func distinctSliceLinear[T comparable](input []T) []T {
	r := make([]T, 0, len(input))
	for _, i := range input {
		// 使用 for range 遍历现有元素，避免使用 slices.Contains 的兼容性问题
		found := false
		for _, existing := range r {
			if existing == i {
				found = true
				break
			}
		}
		if !found {
			r = append(r, i)
		}
	}
	return r
}

// MergeComponents 合并多个组件列表，去重时优先保留直接依赖的组件
// 并合并所有依赖模块的列表
func MergeComponents(allComponents []model.Component) []model.Component {
	if len(allComponents) == 0 {
		return allComponents
	}

	// 使用 map 去重，key 为 "名称:版本"
	componentMap := make(map[string]model.Component, len(allComponents))

	for _, comp := range allComponents {
		key := comp.CompName + ":" + comp.CompVersion

		if existing, exists := componentMap[key]; exists {
			// 优先保留直接依赖的组件
			if comp.IsDirectDependency && !existing.IsDirectDependency {
				// 如果当前是直接依赖且已有组件是间接依赖，使用当前组件
				componentMap[key] = comp
			} else {
				// 否则合并依赖模块列表
				moduleList := make([]string, 0, len(existing.DependentModules)+len(comp.DependentModules))
				moduleList = append(moduleList, existing.DependentModules...)
				moduleList = append(moduleList, comp.DependentModules...)
				// 去重
				moduleList = distinctStrings(moduleList)
				// 更新模块列表
				existing.DependentModules = moduleList
				// 如果当前是直接依赖，更新标识
				if comp.IsDirectDependency && !existing.IsDirectDependency {
					existing.IsDirectDependency = true
				}
				componentMap[key] = existing
			}
		} else {
			// 新组件，直接添加
			componentMap[key] = comp
		}
	}

	// 将 map 转换为切片
	result := make([]model.Component, 0, len(componentMap))
	for _, comp := range componentMap {
		result = append(result, comp)
	}
	return result
}

// distinctStrings 对字符串切片去重
func distinctStrings(strs []string) []string {
	seen := make(map[string]struct{})
	result := make([]string, 0, len(strs))
	for _, s := range strs {
		if s == "" {
			continue
		}
		if _, exists := seen[s]; !exists {
			seen[s] = struct{}{}
			result = append(result, s)
		}
	}
	return result
}
