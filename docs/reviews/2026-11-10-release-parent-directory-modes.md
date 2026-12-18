# 签名安装目录权限修复复核

在[契约路径补充](2026-11-10-rest-contract-bundle-paths.md)的真实Pack/Verify/Install回归中发现：umask0077时，docs/contracts仍为0700，非root用户不能读取已签名schema。原安装器只归一化固定目录列表，模板等更深的目录同样未覆盖；原测试只检查文件444，没有检查这些父目录。

实施前设计：从二次核验后的签名manifest文件清单推导全部父目录，去重后按子目录先、根目录最后处理，每项打开目录、chmod0755、fsync并检查错误。仅处理本次private incoming stage内已验证文件的父目录，不改变既有安装、外部路径或运行目录。stage自身最后开放，然后按原流程原子rename并fsync版本根；payload文件仍为444/555。历史包无新增文档仍可安装，深层父目录也获得原本需要的遍历权限。

自评审：不能简单把docs/contracts硬编码进旧列表，否则后续可信嵌套数据仍会复现；不能递归chmod未知外部目录或降低文件私有边界。使用经过原路径/类型/签名校验的manifest推导可保留该边界。测试继续使用同一完整安装/篡改夹具，在原077 umask下检查全部真实父目录0755，验证新文档安装和内容篡改拒绝，neighbor私钥仍拒绝。之后只补真实依赖图影响的offlinebundle/CLI回归及双架构构建，不重复未变全套CI。

首轮真实失败、源码与测试ELF摘要在results/2026-11-10-rest-wire-contract/bundle-delta/failed-r1.json保留。一般安全条件保持，不引入新的发布审批。
