# 正式采样等待期间的旧实验包归档

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

2026-11-13，在四槽正式性能验收的后台等待期间，将已拒绝采用的rc87 auditpair实验x64签名包无损gzip归档，完整解压读取并核对原1309155840字节与SHA-256后，删除冗余未压缩tar，净回收1005748224字节，约0.94GiB。

现行scripts/tests/CI/契约没有直接读取此旧包。删除前检查292个宿主进程的cwd、exe、root、fd、maps及挂载，零引用和权限缺口，不读取进程参数；先持久化恢复索引，再删除原tar副本。原实验失败/负向记录、签名包完整字节、当前rc87双架构包、真实库/依赖与唯一原始证据保留。索引现104份。

```bash
python3 scripts/restore-release-archive.py osv-sandbox-2026.11.13-rc87-auditpair-r1-linux-amd64.test-signed.tar
```

见[回收清单]（历史附件已缺失，原路径：`../../results/2026-11-13-idle-cleanup/r4/receipt.json`）、[引用检查]（历史附件已缺失，原路径：`../../results/2026-11-13-idle-cleanup/r4/host-references.json`）及[恢复索引]（历史附件已缺失，原路径：`../../dist/archive/index.json`）。归档不表示重新采用实验，也不重放其原任务。
