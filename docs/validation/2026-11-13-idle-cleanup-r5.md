# 后台等待期间的rc86历史包归档

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

2026-11-13，将rc86双架构历史签名包无损gzip归档，完整解压读取并核对原始字节数及SHA-256后移除两份冗余未压缩tar。净回收1661009920字节，约1.55GiB；恢复索引现106份。

删除前核对299个宿主进程的文件引用及挂载，零引用和权限缺口，不读取进程参数；先持久化索引再移除原副本。当前rc87包、实际运行库、构建依赖和唯一验证证据保持，rc86签名包的全部字节仍可恢复。

```bash
python3 scripts/restore-release-archive.py osv-sandbox-2026.11.12-rc86-linux-amd64.test-signed.tar
python3 scripts/restore-release-archive.py osv-sandbox-2026.11.12-rc86-linux-arm64.test-signed.tar
```

见[回收清单]（历史附件已缺失，原路径：`../../results/2026-11-13-idle-cleanup/r5/receipt.json`）、[引用检查]（历史附件已缺失，原路径：`../../results/2026-11-13-idle-cleanup/r5/host-references.json`）和[恢复索引]（历史附件已缺失，原路径：`../../dist/archive/index.json`）。恢复历史包不会重放原任务。
