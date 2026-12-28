# Log — amgo-meta-only

- 2026-12-28 start: path=Bugfix item=

- 2026-12-28 impl: 临时目录回归用例先红（ba68db02b465）后绿；删除本地/主目录、身份文件及发现逻辑的旧回退。未操作真实项目数据。
- verification: go test ./... PASS；运行源码无旧目录字面量，仅回归测试保留旧名。
- 2026-12-28 review def1c947: CONCERNS (1 findings)
- 2026-12-28 review 6efc2290: PASS (1 findings)
- 2026-12-28 shipped (evidence de61afa9917c, review 6efc2290-2076-4172-a069-4e9b2ce59836)
