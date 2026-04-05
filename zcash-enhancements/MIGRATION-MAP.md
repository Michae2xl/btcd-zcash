# Migration Map — Bitcoin → Zcash RPC

This file maps every Bitcoin RPC call found in the source code to its Zcash equivalent.
Use `zcash_rpc.*` (in zcash-enhancements/) as a drop-in replacement.

## RPC Call Mapping

| File | Line | Bitcoin Call | Zcash Equivalent | Shielded? | Notes |
|------|------|-------------|------------------|-----------|-------|
| `blockchain/chain.go` | 614 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `blockchain/chain.go` | 759 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `blockchain/chainio.go` | 266 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `blockchain/chainio.go` | 274 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `blockchain/chainio.go` | 1091 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `blockchain/chainio.go` | 1307 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `blockchain/error.go` | 221 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `blockchain/validate.go` | 900 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `blockchain/weight.go` | 48 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `blockchain/weight.go` | 52 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 201 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 202 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 207 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 212 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 213 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 219 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `btcjson/chainsvrcmds.go` | 219 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 220 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `btcjson/chainsvrcmds.go` | 220 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 222 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `btcjson/chainsvrcmds.go` | 222 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 223 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `btcjson/chainsvrcmds.go` | 223 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 224 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `btcjson/chainsvrcmds.go` | 224 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 225 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `btcjson/chainsvrcmds.go` | 225 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 228 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 229 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 231 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 232 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 233 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 234 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 237 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 246 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 247 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 252 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 253 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 257 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 258 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 264 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 265 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 269 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 270 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 271 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 272 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 277 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 278 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 283 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 284 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 285 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 286 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 321 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 322 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 327 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 328 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 329 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 330 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 338 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 361 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 412 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 413 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 417 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 418 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 422 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 423 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 557 | `getmempoolinfo` | `getmempoolinfo` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 558 | `getmempoolinfo` | `getmempoolinfo` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 560 | `getmempoolinfo` | `getmempoolinfo` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 562 | `getmempoolinfo` | `getmempoolinfo` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 563 | `getmempoolinfo` | `getmempoolinfo` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 652 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `btcjson/chainsvrcmds.go` | 656 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `btcjson/chainsvrcmds.go` | 661 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `btcjson/chainsvrcmds.go` | 662 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `btcjson/chainsvrcmds.go` | 666 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `btcjson/chainsvrcmds.go` | 667 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `btcjson/chainsvrcmds.go` | 812 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `btcjson/chainsvrcmds.go` | 878 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `btcjson/chainsvrcmds.go` | 879 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `btcjson/chainsvrcmds.go` | 884 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `btcjson/chainsvrcmds.go` | 885 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `btcjson/chainsvrcmds.go` | 889 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `btcjson/chainsvrcmds.go` | 890 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `btcjson/chainsvrcmds.go` | 898 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `btcjson/chainsvrcmds.go` | 899 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `btcjson/chainsvrcmds.go` | 903 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `btcjson/chainsvrcmds.go` | 904 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `btcjson/chainsvrcmds.go` | 990 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `btcjson/chainsvrcmds.go` | 991 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `btcjson/chainsvrcmds.go` | 995 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `btcjson/chainsvrcmds.go` | 996 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `btcjson/chainsvrcmds.go` | 997 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `btcjson/chainsvrcmds.go` | 998 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `btcjson/chainsvrcmds.go` | 1116 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 1117 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `btcjson/chainsvrcmds.go` | 1117 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 1118 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 1119 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 1120 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 1121 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 1122 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 1123 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 1135 | `getmempoolinfo` | `getmempoolinfo` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds.go` | 1143 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `btcjson/chainsvrcmds.go` | 1154 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `btcjson/chainsvrcmds.go` | 1161 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `btcjson/chainsvrcmds_test.go` | 306 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 308 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 311 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 313 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 314 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 320 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 322 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 325 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 327 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 328 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 334 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 336 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 339 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 341 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 342 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 348 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 350 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 353 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 355 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 356 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 362 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `btcjson/chainsvrcmds_test.go` | 362 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 364 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `btcjson/chainsvrcmds_test.go` | 364 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 367 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `btcjson/chainsvrcmds_test.go` | 367 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 369 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `btcjson/chainsvrcmds_test.go` | 369 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 370 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `btcjson/chainsvrcmds_test.go` | 370 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 373 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 375 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 378 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 380 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 381 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 384 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 386 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 389 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 391 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 392 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 395 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 397 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 400 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 402 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 403 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 406 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 408 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 411 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 413 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 414 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 417 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 419 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 422 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 424 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 425 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 431 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 433 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 436 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 438 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 439 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 444 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 446 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 449 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 451 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 452 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 457 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 459 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 462 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 464 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 465 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 471 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 473 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 476 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 478 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 479 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 485 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 487 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 490 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 492 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 493 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 496 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 498 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 505 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 507 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 508 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 516 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 518 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 528 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 530 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 531 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 542 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 544 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 554 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 556 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 557 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 717 | `getmempoolinfo` | `getmempoolinfo` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 719 | `getmempoolinfo` | `getmempoolinfo` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 722 | `getmempoolinfo` | `getmempoolinfo` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 724 | `getmempoolinfo` | `getmempoolinfo` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 725 | `getmempoolinfo` | `getmempoolinfo` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 866 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `btcjson/chainsvrcmds_test.go` | 868 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `btcjson/chainsvrcmds_test.go` | 871 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `btcjson/chainsvrcmds_test.go` | 873 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `btcjson/chainsvrcmds_test.go` | 874 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `btcjson/chainsvrcmds_test.go` | 880 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `btcjson/chainsvrcmds_test.go` | 882 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `btcjson/chainsvrcmds_test.go` | 885 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `btcjson/chainsvrcmds_test.go` | 887 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `btcjson/chainsvrcmds_test.go` | 888 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `btcjson/chainsvrcmds_test.go` | 1006 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 1009 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 1011 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 1013 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrcmds_test.go` | 1226 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `btcjson/chainsvrcmds_test.go` | 1228 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `btcjson/chainsvrcmds_test.go` | 1231 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `btcjson/chainsvrcmds_test.go` | 1233 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `btcjson/chainsvrcmds_test.go` | 1234 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `btcjson/chainsvrcmds_test.go` | 1242 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `btcjson/chainsvrcmds_test.go` | 1244 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `btcjson/chainsvrcmds_test.go` | 1247 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `btcjson/chainsvrcmds_test.go` | 1249 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `btcjson/chainsvrcmds_test.go` | 1250 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `btcjson/chainsvrcmds_test.go` | 1258 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `btcjson/chainsvrcmds_test.go` | 1260 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `btcjson/chainsvrcmds_test.go` | 1263 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `btcjson/chainsvrcmds_test.go` | 1265 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `btcjson/chainsvrcmds_test.go` | 1266 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `btcjson/chainsvrcmds_test.go` | 1371 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `btcjson/chainsvrcmds_test.go` | 1373 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `btcjson/chainsvrcmds_test.go` | 1376 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `btcjson/chainsvrcmds_test.go` | 1378 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `btcjson/chainsvrcmds_test.go` | 1379 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `btcjson/chainsvrresults.go` | 19 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrresults.go` | 20 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrresults.go` | 22 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrresults.go` | 37 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrresults.go` | 38 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrresults.go` | 69 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrresults.go` | 70 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrresults.go` | 71 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrresults.go` | 73 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrresults.go` | 74 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrresults.go` | 75 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrresults.go` | 95 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrresults.go` | 96 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrresults.go` | 97 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrresults.go` | 99 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrresults.go` | 100 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrresults.go` | 101 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrresults.go` | 226 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `btcjson/chainsvrresults.go` | 226 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrresults.go` | 228 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `btcjson/chainsvrresults.go` | 228 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrresults.go` | 245 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrresults.go` | 247 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrresults.go` | 252 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrresults.go` | 253 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrresults.go` | 254 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrresults.go` | 264 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrresults.go` | 265 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrresults.go` | 266 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrresults.go` | 270 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrresults.go` | 272 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrresults.go` | 282 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrresults.go` | 284 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrresults.go` | 285 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/chainsvrresults.go` | 343 | `getmempoolinfo` | `getmempoolinfo` | No | Same RPC — works identically. |
| `btcjson/chainsvrresults.go` | 345 | `getmempoolinfo` | `getmempoolinfo` | No | Same RPC — works identically. |
| `btcjson/chainsvrresults.go` | 575 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `btcjson/chainsvrresults.go` | 720 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `btcjson/chainsvrresults.go` | 765 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `btcjson/chainsvrresults.go` | 811 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `btcjson/chainsvrresults.go` | 812 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `btcjson/chainsvrresults.go` | 816 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `btcjson/chainsvrresults.go` | 817 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `btcjson/cmdinfo_test.go` | 32 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/cmdinfo_test.go` | 33 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/cmdinfo_test.go` | 37 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/cmdinfo_test.go` | 38 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/cmdinfo_test.go` | 89 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/cmdinfo_test.go` | 90 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/cmdinfo_test.go` | 147 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/cmdinfo_test.go` | 148 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/cmdinfo_test.go` | 149 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/cmdinfo_test.go` | 152 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/cmdinfo_test.go` | 153 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/cmdinfo_test.go` | 154 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/cmdparse_test.go` | 389 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/cmdparse_test.go` | 395 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/cmdparse_test.go` | 401 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/cmdparse_test.go` | 497 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/cmdparse_test.go` | 503 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/cmdparse_test.go` | 549 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/cmdparse_test.go` | 559 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/cmdparse_test.go` | 569 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/example_test.go` | 17 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/example_test.go` | 24 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/example_test.go` | 41 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/example_test.go` | 49 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/example_test.go` | 66 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/example_test.go` | 79 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/example_test.go` | 97 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/example_test.go` | 118 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/register_test.go` | 70 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `btcjson/walletsvrcmds.go` | 88 | `dumpprivkey` | `z_exportkey` | Yes | Exports shielded spending key for z-address. |
| `btcjson/walletsvrcmds.go` | 89 | `dumpprivkey` | `z_exportkey` | Yes | Exports shielded spending key for z-address. |
| `btcjson/walletsvrcmds.go` | 93 | `dumpprivkey` | `z_exportkey` | Yes | Exports shielded spending key for z-address. |
| `btcjson/walletsvrcmds.go` | 94 | `dumpprivkey` | `z_exportkey` | Yes | Exports shielded spending key for z-address. |
| `btcjson/walletsvrcmds.go` | 95 | `dumpprivkey` | `z_exportkey` | Yes | Exports shielded spending key for z-address. |
| `btcjson/walletsvrcmds.go` | 96 | `dumpprivkey` | `z_exportkey` | Yes | Exports shielded spending key for z-address. |
| `btcjson/walletsvrcmds.go` | 216 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `btcjson/walletsvrcmds.go` | 217 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `btcjson/walletsvrcmds.go` | 222 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `btcjson/walletsvrcmds.go` | 223 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `btcjson/walletsvrcmds.go` | 227 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `btcjson/walletsvrcmds.go` | 228 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `btcjson/walletsvrcmds.go` | 234 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `btcjson/walletsvrcmds.go` | 235 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `btcjson/walletsvrcmds.go` | 237 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `btcjson/walletsvrcmds.go` | 238 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `btcjson/walletsvrcmds.go` | 239 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `btcjson/walletsvrcmds.go` | 240 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `btcjson/walletsvrcmds.go` | 243 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `btcjson/walletsvrcmds.go` | 244 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `btcjson/walletsvrcmds.go` | 249 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `btcjson/walletsvrcmds.go` | 250 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `btcjson/walletsvrcmds.go` | 254 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `btcjson/walletsvrcmds.go` | 255 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `btcjson/walletsvrcmds.go` | 375 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `btcjson/walletsvrcmds.go` | 376 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `btcjson/walletsvrcmds.go` | 382 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `btcjson/walletsvrcmds.go` | 383 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `btcjson/walletsvrcmds.go` | 387 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `btcjson/walletsvrcmds.go` | 388 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `btcjson/walletsvrcmds.go` | 465 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `btcjson/walletsvrcmds.go` | 466 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `btcjson/walletsvrcmds.go` | 472 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `btcjson/walletsvrcmds.go` | 473 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `btcjson/walletsvrcmds.go` | 477 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `btcjson/walletsvrcmds.go` | 478 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `btcjson/walletsvrcmds.go` | 527 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `btcjson/walletsvrcmds.go` | 528 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `btcjson/walletsvrcmds.go` | 534 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `btcjson/walletsvrcmds.go` | 535 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `btcjson/walletsvrcmds.go` | 539 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `btcjson/walletsvrcmds.go` | 540 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `btcjson/walletsvrcmds.go` | 634 | `sendtoaddress` | `z_sendmany` | Yes | Async operation — returns opid. Supports multiple recipients + memos. |
| `btcjson/walletsvrcmds.go` | 635 | `sendtoaddress` | `z_sendmany` | Yes | Async operation — returns opid. Supports multiple recipients + memos. |
| `btcjson/walletsvrcmds.go` | 642 | `sendtoaddress` | `z_sendmany` | Yes | Async operation — returns opid. Supports multiple recipients + memos. |
| `btcjson/walletsvrcmds.go` | 643 | `sendtoaddress` | `z_sendmany` | Yes | Async operation — returns opid. Supports multiple recipients + memos. |
| `btcjson/walletsvrcmds.go` | 647 | `sendtoaddress` | `z_sendmany` | Yes | Async operation — returns opid. Supports multiple recipients + memos. |
| `btcjson/walletsvrcmds.go` | 648 | `sendtoaddress` | `z_sendmany` | Yes | Async operation — returns opid. Supports multiple recipients + memos. |
| `btcjson/walletsvrcmds.go` | 1101 | `dumpprivkey` | `z_exportkey` | Yes | Exports shielded spending key for z-address. |
| `btcjson/walletsvrcmds.go` | 1110 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `btcjson/walletsvrcmds.go` | 1111 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `btcjson/walletsvrcmds.go` | 1112 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `btcjson/walletsvrcmds.go` | 1119 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `btcjson/walletsvrcmds.go` | 1125 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `btcjson/walletsvrcmds.go` | 1128 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `btcjson/walletsvrcmds.go` | 1134 | `sendtoaddress` | `z_sendmany` | Yes | Async operation — returns opid. Supports multiple recipients + memos. |
| `btcjson/walletsvrcmds_test.go` | 192 | `dumpprivkey` | `z_exportkey` | Yes | Exports shielded spending key for z-address. |
| `btcjson/walletsvrcmds_test.go` | 194 | `dumpprivkey` | `z_exportkey` | Yes | Exports shielded spending key for z-address. |
| `btcjson/walletsvrcmds_test.go` | 197 | `dumpprivkey` | `z_exportkey` | Yes | Exports shielded spending key for z-address. |
| `btcjson/walletsvrcmds_test.go` | 199 | `dumpprivkey` | `z_exportkey` | Yes | Exports shielded spending key for z-address. |
| `btcjson/walletsvrcmds_test.go` | 200 | `dumpprivkey` | `z_exportkey` | Yes | Exports shielded spending key for z-address. |
| `btcjson/walletsvrcmds_test.go` | 324 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `btcjson/walletsvrcmds_test.go` | 326 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `btcjson/walletsvrcmds_test.go` | 329 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `btcjson/walletsvrcmds_test.go` | 331 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `btcjson/walletsvrcmds_test.go` | 332 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `btcjson/walletsvrcmds_test.go` | 338 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `btcjson/walletsvrcmds_test.go` | 340 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `btcjson/walletsvrcmds_test.go` | 343 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `btcjson/walletsvrcmds_test.go` | 345 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `btcjson/walletsvrcmds_test.go` | 346 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `btcjson/walletsvrcmds_test.go` | 352 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `btcjson/walletsvrcmds_test.go` | 354 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `btcjson/walletsvrcmds_test.go` | 357 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `btcjson/walletsvrcmds_test.go` | 359 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `btcjson/walletsvrcmds_test.go` | 360 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `btcjson/walletsvrcmds_test.go` | 366 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `btcjson/walletsvrcmds_test.go` | 368 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `btcjson/walletsvrcmds_test.go` | 371 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `btcjson/walletsvrcmds_test.go` | 373 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `btcjson/walletsvrcmds_test.go` | 374 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `btcjson/walletsvrcmds_test.go` | 377 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `btcjson/walletsvrcmds_test.go` | 379 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `btcjson/walletsvrcmds_test.go` | 382 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `btcjson/walletsvrcmds_test.go` | 384 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `btcjson/walletsvrcmds_test.go` | 385 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `btcjson/walletsvrcmds_test.go` | 391 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `btcjson/walletsvrcmds_test.go` | 393 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `btcjson/walletsvrcmds_test.go` | 396 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `btcjson/walletsvrcmds_test.go` | 398 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `btcjson/walletsvrcmds_test.go` | 399 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `btcjson/walletsvrcmds_test.go` | 405 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `btcjson/walletsvrcmds_test.go` | 407 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `btcjson/walletsvrcmds_test.go` | 410 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `btcjson/walletsvrcmds_test.go` | 412 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `btcjson/walletsvrcmds_test.go` | 413 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `btcjson/walletsvrcmds_test.go` | 556 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `btcjson/walletsvrcmds_test.go` | 558 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `btcjson/walletsvrcmds_test.go` | 561 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `btcjson/walletsvrcmds_test.go` | 563 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `btcjson/walletsvrcmds_test.go` | 564 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `btcjson/walletsvrcmds_test.go` | 571 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `btcjson/walletsvrcmds_test.go` | 573 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `btcjson/walletsvrcmds_test.go` | 576 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `btcjson/walletsvrcmds_test.go` | 578 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `btcjson/walletsvrcmds_test.go` | 579 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `btcjson/walletsvrcmds_test.go` | 586 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `btcjson/walletsvrcmds_test.go` | 588 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `btcjson/walletsvrcmds_test.go` | 591 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `btcjson/walletsvrcmds_test.go` | 593 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `btcjson/walletsvrcmds_test.go` | 594 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `btcjson/walletsvrcmds_test.go` | 735 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `btcjson/walletsvrcmds_test.go` | 737 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `btcjson/walletsvrcmds_test.go` | 740 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `btcjson/walletsvrcmds_test.go` | 742 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `btcjson/walletsvrcmds_test.go` | 743 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `btcjson/walletsvrcmds_test.go` | 750 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `btcjson/walletsvrcmds_test.go` | 752 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `btcjson/walletsvrcmds_test.go` | 755 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `btcjson/walletsvrcmds_test.go` | 757 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `btcjson/walletsvrcmds_test.go` | 758 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `btcjson/walletsvrcmds_test.go` | 765 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `btcjson/walletsvrcmds_test.go` | 767 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `btcjson/walletsvrcmds_test.go` | 770 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `btcjson/walletsvrcmds_test.go` | 772 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `btcjson/walletsvrcmds_test.go` | 773 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `btcjson/walletsvrcmds_test.go` | 780 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `btcjson/walletsvrcmds_test.go` | 782 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `btcjson/walletsvrcmds_test.go` | 785 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `btcjson/walletsvrcmds_test.go` | 787 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `btcjson/walletsvrcmds_test.go` | 788 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `btcjson/walletsvrcmds_test.go` | 952 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `btcjson/walletsvrcmds_test.go` | 954 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `btcjson/walletsvrcmds_test.go` | 957 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `btcjson/walletsvrcmds_test.go` | 959 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `btcjson/walletsvrcmds_test.go` | 960 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `btcjson/walletsvrcmds_test.go` | 967 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `btcjson/walletsvrcmds_test.go` | 969 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `btcjson/walletsvrcmds_test.go` | 972 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `btcjson/walletsvrcmds_test.go` | 974 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `btcjson/walletsvrcmds_test.go` | 975 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `btcjson/walletsvrcmds_test.go` | 982 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `btcjson/walletsvrcmds_test.go` | 984 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `btcjson/walletsvrcmds_test.go` | 987 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `btcjson/walletsvrcmds_test.go` | 989 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `btcjson/walletsvrcmds_test.go` | 990 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `btcjson/walletsvrcmds_test.go` | 997 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `btcjson/walletsvrcmds_test.go` | 999 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `btcjson/walletsvrcmds_test.go` | 1002 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `btcjson/walletsvrcmds_test.go` | 1005 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `btcjson/walletsvrcmds_test.go` | 1006 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `btcjson/walletsvrcmds_test.go` | 1208 | `sendtoaddress` | `z_sendmany` | Yes | Async operation — returns opid. Supports multiple recipients + memos. |
| `btcjson/walletsvrcmds_test.go` | 1210 | `sendtoaddress` | `z_sendmany` | Yes | Async operation — returns opid. Supports multiple recipients + memos. |
| `btcjson/walletsvrcmds_test.go` | 1213 | `sendtoaddress` | `z_sendmany` | Yes | Async operation — returns opid. Supports multiple recipients + memos. |
| `btcjson/walletsvrcmds_test.go` | 1215 | `sendtoaddress` | `z_sendmany` | Yes | Async operation — returns opid. Supports multiple recipients + memos. |
| `btcjson/walletsvrcmds_test.go` | 1216 | `sendtoaddress` | `z_sendmany` | Yes | Async operation — returns opid. Supports multiple recipients + memos. |
| `btcjson/walletsvrcmds_test.go` | 1224 | `sendtoaddress` | `z_sendmany` | Yes | Async operation — returns opid. Supports multiple recipients + memos. |
| `btcjson/walletsvrcmds_test.go` | 1226 | `sendtoaddress` | `z_sendmany` | Yes | Async operation — returns opid. Supports multiple recipients + memos. |
| `btcjson/walletsvrcmds_test.go` | 1229 | `sendtoaddress` | `z_sendmany` | Yes | Async operation — returns opid. Supports multiple recipients + memos. |
| `btcjson/walletsvrcmds_test.go` | 1232 | `sendtoaddress` | `z_sendmany` | Yes | Async operation — returns opid. Supports multiple recipients + memos. |
| `btcjson/walletsvrcmds_test.go` | 1233 | `sendtoaddress` | `z_sendmany` | Yes | Async operation — returns opid. Supports multiple recipients + memos. |
| `btcjson/walletsvrresults.go` | 269 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `btcjson/walletsvrresults.go` | 271 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `btcjson/walletsvrresults.go` | 286 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `btcjson/walletsvrresults.go` | 287 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `btcjson/walletsvrresults.go` | 325 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `btcjson/walletsvrresults.go` | 326 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `btcjson/walletsvrresults.go` | 327 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `btcjson/walletsvrresults.go` | 348 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `btcjson/walletsvrresults.go` | 356 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `btcjson/walletsvrresults.go` | 357 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `cmd/addblock/config.go` | 47 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `config.go` | 179 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `connmgr/connmanager.go` | 139 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `connmgr/connmanager.go` | 141 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `connmgr/connmanager.go` | 224 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `connmgr/connmanager.go` | 386 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `connmgr/connmanager.go` | 412 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `connmgr/connmanager_test.go` | 93 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `connmgr/connmanager_test.go` | 192 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `connmgr/connmanager_test.go` | 364 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `doc.go` | 150 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `integration/bip0009_test.go` | 37 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/bip0009_test.go` | 57 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/bip0009_test.go` | 69 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `integration/bip0009_test.go` | 69 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/bip0009_test.go` | 92 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `integration/bip0009_test.go` | 92 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/bip0009_test.go` | 100 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `integration/bip0009_test.go` | 100 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/bip0009_test.go` | 110 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `integration/bip0009_test.go` | 110 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/bip0009_test.go` | 165 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `integration/bip0009_test.go` | 165 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/chain_test.go` | 142 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `integration/csv_fork_test.go` | 61 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `integration/csv_fork_test.go` | 156 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `integration/csv_fork_test.go` | 156 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/csv_fork_test.go` | 172 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `integration/csv_fork_test.go` | 203 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `integration/csv_fork_test.go` | 203 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/csv_fork_test.go` | 225 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `integration/csv_fork_test.go` | 225 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/csv_fork_test.go` | 262 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `integration/csv_fork_test.go` | 371 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/csv_fork_test.go` | 455 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `integration/csv_fork_test.go` | 475 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `integration/csv_fork_test.go` | 499 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `integration/csv_fork_test.go` | 499 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/csv_fork_test.go` | 536 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `integration/csv_fork_test.go` | 558 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/csv_fork_test.go` | 658 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `integration/getchaintips_test.go` | 15 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/getchaintips_test.go` | 182 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/getchaintips_test.go` | 196 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/getchaintips_test.go` | 213 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/getchaintips_test.go` | 227 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/getchaintips_test.go` | 233 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/getchaintips_test.go` | 248 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/getchaintips_test.go` | 261 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/getchaintips_test.go` | 267 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/getchaintips_test.go` | 282 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/getchaintips_test.go` | 294 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/getchaintips_test.go` | 300 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/getchaintips_test.go` | 316 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/getchaintips_test.go` | 328 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/getchaintips_test.go` | 334 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/getchaintips_test.go` | 340 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/invalidate_reconsider_block_test.go` | 39 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/invalidate_reconsider_block_test.go` | 49 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/prune_test.go` | 33 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `integration/prune_test.go` | 33 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/reorg_test.go` | 94 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/reorg_test.go` | 96 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/rpcserver_test.go` | 56 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/rpcserver_test.go` | 58 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/rpcserver_test.go` | 68 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/rpcserver_test.go` | 78 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/rpcserver_test.go` | 90 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/rpcserver_test.go` | 92 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/rpcserver_test.go` | 109 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/rpcserver_test.go` | 111 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/rpcserver_test.go` | 146 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/rpcserver_test.go` | 152 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/rpcserver_test.go` | 294 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/rpcserver_test.go` | 295 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/rpctest/memwallet.go` | 460 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `integration/rpctest/memwallet.go` | 474 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `integration/rpctest/rpc_harness.go` | 508 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/rpctest/rpc_harness_test.go` | 47 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/rpctest/rpc_harness_test.go` | 214 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `integration/rpctest/rpc_harness_test.go` | 266 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `integration/rpctest/rpc_harness_test.go` | 375 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/rpctest/rpc_harness_test.go` | 376 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/rpctest/rpc_harness_test.go` | 385 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/rpctest/rpc_harness_test.go` | 387 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/rpctest/rpc_harness_test.go` | 446 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/rpctest/rpc_harness_test.go` | 448 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/rpctest/rpc_harness_test.go` | 460 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `integration/rpctest/rpc_harness_test.go` | 462 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `mining/mining.go` | 385 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `netsync/manager.go` | 796 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `netsync/manager.go` | 1219 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `netsync/manager.go` | 1232 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `peer/doc.go` | 45 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `peer/doc.go` | 112 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `peer/doc.go` | 123 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `peer/log.go` | 190 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `peer/peer.go` | 149 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `peer/peer.go` | 151 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `peer/peer.go` | 475 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `peer/peer.go` | 476 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `peer/peer.go` | 477 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `peer/peer.go` | 915 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `peer/peer.go` | 919 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `peer/peer.go` | 921 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `peer/peer.go` | 927 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `peer/peer.go` | 928 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `peer/peer.go` | 929 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `peer/peer.go` | 930 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `peer/peer.go` | 931 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `peer/peer.go` | 932 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `peer/peer.go` | 935 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `peer/peer.go` | 940 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `peer/peer.go` | 941 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `peer/peer.go` | 950 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `peer/peer.go` | 952 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `peer/peer.go` | 953 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `peer/peer.go` | 954 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `peer/peer.go` | 955 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `peer/peer.go` | 959 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `peer/peer.go` | 1260 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `peer/peer.go` | 1592 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `peer/peer.go` | 1593 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `peer/peer.go` | 1594 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `peer/peer_test.go` | 394 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `peer/peer_test.go` | 536 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `peer/peer_test.go` | 537 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `peer/peer_test.go` | 741 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `peer/peer_test.go` | 742 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 55 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 58 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 73 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 78 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 81 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 91 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 98 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 99 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 100 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 108 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 109 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 136 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 140 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 141 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 147 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 148 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 155 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 157 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 159 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 160 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 163 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 164 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 165 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 173 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 174 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 180 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 188 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 192 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 193 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 198 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 200 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 201 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 208 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 211 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 212 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 213 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 214 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 217 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 218 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 219 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 227 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 228 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 233 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 242 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 246 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 247 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 253 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 257 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 258 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 265 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 268 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 269 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 270 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 271 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 274 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 275 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 276 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 280 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 295 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 299 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 300 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 301 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 305 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 307 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 308 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 421 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcclient/chain.go` | 421 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 422 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcclient/chain.go` | 422 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 423 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcclient/chain.go` | 423 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 428 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcclient/chain.go` | 428 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 429 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcclient/chain.go` | 429 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 431 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcclient/chain.go` | 431 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 432 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcclient/chain.go` | 432 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 439 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcclient/chain.go` | 439 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 440 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcclient/chain.go` | 440 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 441 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcclient/chain.go` | 441 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 466 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcclient/chain.go` | 466 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 471 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcclient/chain.go` | 471 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 483 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcclient/chain.go` | 483 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 491 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcclient/chain.go` | 491 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 495 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcclient/chain.go` | 495 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 496 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcclient/chain.go` | 496 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 497 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcclient/chain.go` | 497 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 498 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcclient/chain.go` | 498 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 504 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcclient/chain.go` | 504 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 507 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcclient/chain.go` | 507 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 508 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcclient/chain.go` | 508 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 511 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 512 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 513 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 517 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 523 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 532 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 536 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 537 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 540 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 544 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 545 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 546 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 549 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 550 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 551 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 555 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 570 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 574 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 575 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 576 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 580 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 582 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 583 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 586 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 587 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 588 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 592 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 620 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 624 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 625 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 631 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 635 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 637 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 639 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 640 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 643 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 644 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 645 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 649 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 656 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 665 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 669 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 670 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 676 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 680 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 683 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 684 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 685 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 1301 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 1302 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 1303 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 1307 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 1313 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 1322 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 1326 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 1327 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 1332 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 1336 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 1338 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain.go` | 1339 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain_test.go` | 17 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcclient/chain_test.go` | 17 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain_test.go` | 18 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcclient/chain_test.go` | 18 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain_test.go` | 20 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcclient/chain_test.go` | 20 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain_test.go` | 61 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcclient/chain_test.go` | 61 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain_test.go` | 76 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcclient/chain_test.go` | 76 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain_test.go` | 106 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain_test.go` | 107 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain_test.go` | 122 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/chain_test.go` | 123 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/doc.go` | 147 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `rpcclient/errors.go` | 29 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `rpcclient/errors.go` | 32 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `rpcclient/errors.go` | 35 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `rpcclient/errors.go` | 48 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `rpcclient/errors.go` | 359 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `rpcclient/errors.go` | 360 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `rpcclient/examples/btcdwebsockets/main.go` | 59 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/examples/btcwalletwebsockets/main.go` | 50 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `rpcclient/examples/zcashcorehttp/main.go` | 31 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/examples/zcashcorehttpbulk/main.go` | 32 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/examples/zcashcorehttpbulk/main.go` | 33 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/examples/zcashcorehttpbulk/main.go` | 34 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/examples/zcashcorehttpbulk/main.go` | 35 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/examples/zcashcorehttpbulk/main.go` | 36 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/examples/zcashcoreunixsocket/main.go` | 34 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/mining.go` | 464 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/mining.go` | 465 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/mining.go` | 466 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/mining.go` | 470 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/mining.go` | 477 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/mining.go` | 486 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/mining.go` | 490 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/mining.go` | 491 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/mining.go` | 492 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/mining.go` | 496 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/mining.go` | 497 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/mining.go` | 498 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcclient/rawtransactions.go` | 68 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `rpcclient/rawtransactions.go` | 69 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `rpcclient/rawtransactions.go` | 70 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `rpcclient/rawtransactions.go` | 74 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `rpcclient/rawtransactions.go` | 101 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `rpcclient/rawtransactions.go` | 105 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `rpcclient/rawtransactions.go` | 106 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `rpcclient/rawtransactions.go` | 112 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `rpcclient/rawtransactions.go` | 116 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `rpcclient/rawtransactions.go` | 118 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `rpcclient/rawtransactions.go` | 120 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `rpcclient/rawtransactions.go` | 121 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `rpcclient/rawtransactions.go` | 124 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `rpcclient/rawtransactions.go` | 125 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `rpcclient/rawtransactions.go` | 127 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `rpcclient/rawtransactions.go` | 131 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `rpcclient/rawtransactions.go` | 147 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `rpcclient/rawtransactions.go` | 151 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `rpcclient/rawtransactions.go` | 152 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `rpcclient/rawtransactions.go` | 158 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `rpcclient/rawtransactions.go` | 162 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `rpcclient/rawtransactions.go` | 165 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `rpcclient/rawtransactions.go` | 166 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `rpcclient/rawtransactions.go` | 167 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `rpcclient/rawtransactions.go` | 314 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `rpcclient/rawtransactions.go` | 315 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `rpcclient/rawtransactions.go` | 316 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `rpcclient/rawtransactions.go` | 321 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `rpcclient/rawtransactions.go` | 337 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `rpcclient/rawtransactions.go` | 341 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `rpcclient/rawtransactions.go` | 342 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `rpcclient/rawtransactions.go` | 353 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `rpcclient/rawtransactions.go` | 361 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `rpcclient/rawtransactions.go` | 372 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `rpcclient/rawtransactions.go` | 375 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `rpcclient/rawtransactions.go` | 381 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `rpcclient/rawtransactions.go` | 383 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `rpcclient/rawtransactions.go` | 384 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `rpcclient/wallet.go` | 62 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `rpcclient/wallet.go` | 186 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `rpcclient/wallet.go` | 187 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `rpcclient/wallet.go` | 188 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `rpcclient/wallet.go` | 189 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `rpcclient/wallet.go` | 193 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `rpcclient/wallet.go` | 194 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `rpcclient/wallet.go` | 196 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `rpcclient/wallet.go` | 202 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `rpcclient/wallet.go` | 203 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `rpcclient/wallet.go` | 212 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `rpcclient/wallet.go` | 216 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `rpcclient/wallet.go` | 217 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `rpcclient/wallet.go` | 218 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `rpcclient/wallet.go` | 222 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `rpcclient/wallet.go` | 226 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `rpcclient/wallet.go` | 227 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `rpcclient/wallet.go` | 228 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `rpcclient/wallet.go` | 232 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `rpcclient/wallet.go` | 236 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `rpcclient/wallet.go` | 237 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `rpcclient/wallet.go` | 238 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `rpcclient/wallet.go` | 242 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `rpcclient/wallet.go` | 246 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `rpcclient/wallet.go` | 247 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `rpcclient/wallet.go` | 253 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `rpcclient/wallet.go` | 257 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `rpcclient/wallet.go` | 260 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `rpcclient/wallet.go` | 261 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `rpcclient/wallet.go` | 264 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `rpcclient/wallet.go` | 267 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `rpcclient/wallet.go` | 268 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `rpcclient/wallet.go` | 271 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `rpcclient/wallet.go` | 274 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `rpcclient/wallet.go` | 275 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `rpcclient/wallet.go` | 278 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `rpcclient/wallet.go` | 281 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `rpcclient/wallet.go` | 282 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `rpcclient/wallet.go` | 417 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `rpcclient/wallet.go` | 512 | `sendtoaddress` | `z_sendmany` | Yes | Async operation — returns opid. Supports multiple recipients + memos. |
| `rpcclient/wallet.go` | 513 | `sendtoaddress` | `z_sendmany` | Yes | Async operation — returns opid. Supports multiple recipients + memos. |
| `rpcclient/wallet.go` | 514 | `sendtoaddress` | `z_sendmany` | Yes | Async operation — returns opid. Supports multiple recipients + memos. |
| `rpcclient/wallet.go` | 518 | `sendtoaddress` | `z_sendmany` | Yes | Async operation — returns opid. Supports multiple recipients + memos. |
| `rpcclient/wallet.go` | 534 | `sendtoaddress` | `z_sendmany` | Yes | Async operation — returns opid. Supports multiple recipients + memos. |
| `rpcclient/wallet.go` | 538 | `sendtoaddress` | `z_sendmany` | Yes | Async operation — returns opid. Supports multiple recipients + memos. |
| `rpcclient/wallet.go` | 539 | `sendtoaddress` | `z_sendmany` | Yes | Async operation — returns opid. Supports multiple recipients + memos. |
| `rpcclient/wallet.go` | 541 | `sendtoaddress` | `z_sendmany` | Yes | Async operation — returns opid. Supports multiple recipients + memos. |
| `rpcclient/wallet.go` | 545 | `sendtoaddress` | `z_sendmany` | Yes | Async operation — returns opid. Supports multiple recipients + memos. |
| `rpcclient/wallet.go` | 547 | `sendtoaddress` | `z_sendmany` | Yes | Async operation — returns opid. Supports multiple recipients + memos. |
| `rpcclient/wallet.go` | 553 | `sendtoaddress` | `z_sendmany` | Yes | Async operation — returns opid. Supports multiple recipients + memos. |
| `rpcclient/wallet.go` | 554 | `sendtoaddress` | `z_sendmany` | Yes | Async operation — returns opid. Supports multiple recipients + memos. |
| `rpcclient/wallet.go` | 557 | `sendtoaddress` | `z_sendmany` | Yes | Async operation — returns opid. Supports multiple recipients + memos. |
| `rpcclient/wallet.go` | 561 | `sendtoaddress` | `z_sendmany` | Yes | Async operation — returns opid. Supports multiple recipients + memos. |
| `rpcclient/wallet.go` | 562 | `sendtoaddress` | `z_sendmany` | Yes | Async operation — returns opid. Supports multiple recipients + memos. |
| `rpcclient/wallet.go` | 564 | `sendtoaddress` | `z_sendmany` | Yes | Async operation — returns opid. Supports multiple recipients + memos. |
| `rpcclient/wallet.go` | 567 | `sendtoaddress` | `z_sendmany` | Yes | Async operation — returns opid. Supports multiple recipients + memos. |
| `rpcclient/wallet.go` | 572 | `sendtoaddress` | `z_sendmany` | Yes | Async operation — returns opid. Supports multiple recipients + memos. |
| `rpcclient/wallet.go` | 580 | `sendtoaddress` | `z_sendmany` | Yes | Async operation — returns opid. Supports multiple recipients + memos. |
| `rpcclient/wallet.go` | 584 | `sendtoaddress` | `z_sendmany` | Yes | Async operation — returns opid. Supports multiple recipients + memos. |
| `rpcclient/wallet.go` | 585 | `sendtoaddress` | `z_sendmany` | Yes | Async operation — returns opid. Supports multiple recipients + memos. |
| `rpcclient/wallet.go` | 1062 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `rpcclient/wallet.go` | 1063 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `rpcclient/wallet.go` | 1064 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `rpcclient/wallet.go` | 1071 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `rpcclient/wallet.go` | 1087 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `rpcclient/wallet.go` | 1091 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `rpcclient/wallet.go` | 1092 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `rpcclient/wallet.go` | 1093 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `rpcclient/wallet.go` | 1094 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `rpcclient/wallet.go` | 1101 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `rpcclient/wallet.go` | 1103 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `rpcclient/wallet.go` | 1104 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `rpcclient/wallet.go` | 1107 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `rpcclient/wallet.go` | 1111 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `rpcclient/wallet.go` | 1112 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `rpcclient/wallet.go` | 1113 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `rpcclient/wallet.go` | 1114 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `rpcclient/wallet.go` | 1121 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `rpcclient/wallet.go` | 1123 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `rpcclient/wallet.go` | 1124 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `rpcclient/wallet.go` | 1520 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `rpcclient/wallet.go` | 1521 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `rpcclient/wallet.go` | 1522 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `rpcclient/wallet.go` | 1526 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `rpcclient/wallet.go` | 1532 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `rpcclient/wallet.go` | 1533 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `rpcclient/wallet.go` | 1542 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `rpcclient/wallet.go` | 1546 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `rpcclient/wallet.go` | 1547 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `rpcclient/wallet.go` | 1549 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `rpcclient/wallet.go` | 1553 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `rpcclient/wallet.go` | 1554 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `rpcclient/wallet.go` | 1555 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `rpcclient/wallet.go` | 1675 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `rpcclient/wallet.go` | 1676 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `rpcclient/wallet.go` | 1678 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `rpcclient/wallet.go` | 1682 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `rpcclient/wallet.go` | 1703 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `rpcclient/wallet.go` | 1707 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `rpcclient/wallet.go` | 1711 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `rpcclient/wallet.go` | 1736 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `rpcclient/wallet.go` | 1740 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `rpcclient/wallet.go` | 1741 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `rpcclient/wallet.go` | 1742 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `rpcclient/wallet.go` | 1746 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `rpcclient/wallet.go` | 1750 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `rpcclient/wallet.go` | 1751 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `rpcclient/wallet.go` | 1752 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `rpcclient/wallet.go` | 1755 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `rpcclient/wallet.go` | 1759 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `rpcclient/wallet.go` | 1760 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `rpcclient/wallet.go` | 1761 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `rpcclient/wallet.go` | 1765 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `rpcclient/wallet.go` | 1769 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `rpcclient/wallet.go` | 1770 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `rpcclient/wallet.go` | 1772 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `rpcclient/wallet.go` | 1773 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `rpcclient/wallet.go` | 1775 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `rpcclient/wallet.go` | 1778 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `rpcclient/wallet.go` | 1779 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `rpcclient/wallet.go` | 1780 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `rpcclient/wallet.go` | 1784 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `rpcclient/wallet.go` | 1791 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `rpcclient/wallet.go` | 1800 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `rpcclient/wallet.go` | 1804 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `rpcclient/wallet.go` | 1805 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `rpcclient/wallet.go` | 1806 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `rpcclient/wallet.go` | 1810 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `rpcclient/wallet.go` | 1811 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `rpcclient/wallet.go` | 1812 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `rpcclient/wallet.go` | 2079 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `rpcclient/wallet.go` | 2080 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `rpcclient/wallet.go` | 2081 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `rpcclient/wallet.go` | 2083 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `rpcclient/wallet.go` | 2087 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `rpcclient/wallet.go` | 2093 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `rpcclient/wallet.go` | 2094 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `rpcclient/wallet.go` | 2103 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `rpcclient/wallet.go` | 2107 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `rpcclient/wallet.go` | 2108 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `rpcclient/wallet.go` | 2109 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `rpcclient/wallet.go` | 2113 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `rpcclient/wallet.go` | 2117 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `rpcclient/wallet.go` | 2118 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `rpcclient/wallet.go` | 2120 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `rpcclient/wallet.go` | 2121 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `rpcclient/wallet.go` | 2124 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `rpcclient/wallet.go` | 2128 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `rpcclient/wallet.go` | 2129 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `rpcclient/wallet.go` | 2130 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `rpcclient/wallet.go` | 2134 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `rpcclient/wallet.go` | 2138 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `rpcclient/wallet.go` | 2139 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `rpcclient/wallet.go` | 2141 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `rpcclient/wallet.go` | 2142 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `rpcclient/wallet.go` | 2145 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `rpcclient/wallet.go` | 2150 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `rpcclient/wallet.go` | 2151 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `rpcclient/wallet.go` | 2156 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `rpcclient/wallet.go` | 2160 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `rpcclient/wallet.go` | 2161 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `rpcclient/wallet.go` | 2162 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `rpcclient/wallet.go` | 2326 | `dumpprivkey` | `z_exportkey` | Yes | Exports shielded spending key for z-address. |
| `rpcclient/wallet.go` | 2327 | `dumpprivkey` | `z_exportkey` | Yes | Exports shielded spending key for z-address. |
| `rpcclient/wallet.go` | 2328 | `dumpprivkey` | `z_exportkey` | Yes | Exports shielded spending key for z-address. |
| `rpcclient/wallet.go` | 2333 | `dumpprivkey` | `z_exportkey` | Yes | Exports shielded spending key for z-address. |
| `rpcclient/wallet.go` | 2349 | `dumpprivkey` | `z_exportkey` | Yes | Exports shielded spending key for z-address. |
| `rpcclient/wallet.go` | 2353 | `dumpprivkey` | `z_exportkey` | Yes | Exports shielded spending key for z-address. |
| `rpcclient/wallet.go` | 2354 | `dumpprivkey` | `z_exportkey` | Yes | Exports shielded spending key for z-address. |
| `rpcclient/wallet.go` | 2356 | `dumpprivkey` | `z_exportkey` | Yes | Exports shielded spending key for z-address. |
| `rpcclient/wallet.go` | 2360 | `dumpprivkey` | `z_exportkey` | Yes | Exports shielded spending key for z-address. |
| `rpcclient/wallet.go` | 2365 | `dumpprivkey` | `z_exportkey` | Yes | Exports shielded spending key for z-address. |
| `rpcclient/wallet.go` | 2366 | `dumpprivkey` | `z_exportkey` | Yes | Exports shielded spending key for z-address. |
| `rpcclient/wallet.go` | 2449 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `rpcclient/wallet.go` | 2450 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `rpcclient/wallet.go` | 2451 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `rpcclient/wallet.go` | 2456 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `rpcclient/wallet.go` | 2461 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `rpcclient/wallet.go` | 2465 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `rpcclient/wallet.go` | 2466 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `rpcclient/wallet.go` | 2472 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `rpcclient/wallet.go` | 2476 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `rpcclient/wallet.go` | 2478 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `rpcclient/wallet.go` | 2479 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `rpcclient/wallet.go` | 2482 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `rpcclient/wallet.go` | 2486 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `rpcclient/wallet.go` | 2487 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `rpcclient/wallet.go` | 2493 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `rpcclient/wallet.go` | 2497 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `rpcclient/wallet.go` | 2499 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `rpcclient/wallet.go` | 2500 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `rpcclient/wallet.go` | 2503 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `rpcclient/wallet.go` | 2507 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `rpcclient/wallet.go` | 2508 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `rpcclient/wallet.go` | 2514 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `rpcclient/wallet.go` | 2518 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `rpcclient/wallet.go` | 2521 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `rpcclient/wallet.go` | 2522 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `rpcserver.go` | 65 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 85 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 96 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 103 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 146 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 147 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcserver.go` | 147 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 148 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 149 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 150 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 151 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 162 | `getmempoolinfo` | `getmempoolinfo` | No | Same RPC — works identically. |
| `rpcserver.go` | 169 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `rpcserver.go` | 177 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `rpcserver.go` | 183 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `rpcserver.go` | 199 | `dumpprivkey` | `z_exportkey` | Yes | Exports shielded spending key for z-address. |
| `rpcserver.go` | 205 | `getbalance` | `z_gettotalbalance` | Yes | Returns {transparent, private, total}. Use 'private' for shielded balance. |
| `rpcserver.go` | 206 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `rpcserver.go` | 214 | `importprivkey` | `z_importkey` | Yes | Imports shielded spending key. Triggers rescan. |
| `rpcserver.go` | 221 | `listreceivedbyaddress` | `z_listreceivedbyaddress` | Yes | Lists amounts received by a shielded address. |
| `rpcserver.go` | 224 | `listunspent` | `z_listunspent` | Yes | Lists shielded notes. Different schema from transparent listunspent. |
| `rpcserver.go` | 229 | `sendtoaddress` | `z_sendmany` | Yes | Async operation — returns opid. Supports multiple recipients + memos. |
| `rpcserver.go` | 270 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 271 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 272 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 273 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 284 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `rpcserver.go` | 289 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `rpcserver.go` | 292 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `rpcserver.go` | 341 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 1073 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 1074 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 1075 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 1130 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 1142 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 1193 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcserver.go` | 1193 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 1194 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcserver.go` | 1194 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 1201 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcserver.go` | 1201 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 1322 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 1323 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 1328 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 1329 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 1330 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 1342 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 1343 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 1344 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 1393 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 1686 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 1690 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 1714 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 1750 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 1768 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 1817 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 1831 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 1841 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 1927 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 1934 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 1992 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 2116 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 2120 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 2176 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 2180 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 2181 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 2192 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 2194 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 2371 | `getmempoolinfo` | `getmempoolinfo` | No | Same RPC — works identically. |
| `rpcserver.go` | 2372 | `getmempoolinfo` | `getmempoolinfo` | No | Same RPC — works identically. |
| `rpcserver.go` | 2380 | `getmempoolinfo` | `getmempoolinfo` | No | Same RPC — works identically. |
| `rpcserver.go` | 2623 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `rpcserver.go` | 2624 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `rpcserver.go` | 2625 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `rpcserver.go` | 3429 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `rpcserver.go` | 3430 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `rpcserver.go` | 3431 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `rpcserver.go` | 3518 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 3522 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `rpcserver.go` | 3653 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `rpcserver.go` | 3654 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `rpcserver.go` | 3655 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `rpcserver.go` | 3657 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `rpcserver.go` | 4094 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 4102 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserver.go` | 4878 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 164 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 165 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 166 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 167 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 168 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 169 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 170 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 172 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcserverhelp.go` | 172 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 173 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcserverhelp.go` | 173 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 175 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcserverhelp.go` | 175 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 176 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcserverhelp.go` | 176 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 177 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcserverhelp.go` | 177 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 178 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcserverhelp.go` | 178 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 179 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcserverhelp.go` | 179 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 180 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcserverhelp.go` | 180 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 181 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcserverhelp.go` | 181 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 182 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcserverhelp.go` | 182 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 183 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcserverhelp.go` | 183 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 184 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcserverhelp.go` | 184 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 185 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcserverhelp.go` | 185 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 186 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcserverhelp.go` | 186 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 187 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcserverhelp.go` | 187 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 188 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcserverhelp.go` | 188 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 189 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcserverhelp.go` | 189 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 242 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 243 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 244 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 245 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 246 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 247 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 248 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 249 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 250 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 251 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 252 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 253 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 254 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 255 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 256 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 257 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 258 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 259 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 261 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 262 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 263 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 265 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 266 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 267 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 268 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 270 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 271 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 272 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 273 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 274 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 275 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 276 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 278 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 279 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 280 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 281 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 282 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 283 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 284 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 285 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 286 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 287 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 288 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 289 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 290 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 304 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 305 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 306 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 307 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 308 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 309 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 310 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 311 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 313 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 314 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 316 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 317 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 318 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 319 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 320 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 321 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 322 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 323 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 324 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 325 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 326 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 327 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 328 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 329 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 330 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 331 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 332 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 333 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 334 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 335 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 336 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 337 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 338 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 339 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 340 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 341 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 343 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 344 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 346 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 347 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 348 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 349 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 350 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 432 | `getmempoolinfo` | `getmempoolinfo` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 433 | `getmempoolinfo` | `getmempoolinfo` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 435 | `getmempoolinfo` | `getmempoolinfo` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 436 | `getmempoolinfo` | `getmempoolinfo` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 437 | `getmempoolinfo` | `getmempoolinfo` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 526 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `rpcserverhelp.go` | 527 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `rpcserverhelp.go` | 528 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `rpcserverhelp.go` | 529 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `rpcserverhelp.go` | 530 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `rpcserverhelp.go` | 531 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `rpcserverhelp.go` | 532 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `rpcserverhelp.go` | 581 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `rpcserverhelp.go` | 582 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `rpcserverhelp.go` | 583 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `rpcserverhelp.go` | 584 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `rpcserverhelp.go` | 585 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `rpcserverhelp.go` | 614 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `rpcserverhelp.go` | 615 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `rpcserverhelp.go` | 616 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `rpcserverhelp.go` | 617 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `rpcserverhelp.go` | 618 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `rpcserverhelp.go` | 619 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `rpcserverhelp.go` | 620 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `rpcserverhelp.go` | 622 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `rpcserverhelp.go` | 623 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `rpcserverhelp.go` | 624 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `rpcserverhelp.go` | 773 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 774 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 775 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 776 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 777 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 778 | `getblockchaininfo` | `getblockchaininfo` | No | Same RPC — works identically on Zcash. |
| `rpcserverhelp.go` | 778 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 789 | `getmempoolinfo` | `getmempoolinfo` | No | Same RPC — works identically. |
| `rpcserverhelp.go` | 796 | `getrawtransaction` | `getrawtransaction` | No | Same RPC — but shielded outputs are encrypted. |
| `rpcserverhelp.go` | 804 | `sendrawtransaction` | `sendrawtransaction` | No | Same RPC — for transparent transactions. |
| `rpcserverhelp.go` | 810 | `validateaddress` | `z_validateaddress` | Yes | Validates z-addresses (zs... prefix). |
| `server.go` | 829 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `server.go` | 831 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `server.go` | 1567 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `server.go` | 1575 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `server.go` | 1664 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `server.go` | 1666 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `server.go` | 2193 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `server.go` | 3093 | `getnewaddress` | `z_getnewaddress` | Yes | Pass 'sapling' for shielded address. Returns zs... prefix. |
| `wire/bench_test.go` | 877 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/bench_test.go` | 878 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/bench_test.go` | 879 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/bench_test.go` | 884 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/bench_test.go` | 896 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/bench_test.go` | 901 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/doc.go` | 51 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/message.go` | 36 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/message.go` | 72 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/message.go` | 99 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/message.go` | 179 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/message.go` | 180 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/message_test.go` | 54 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/message_test.go` | 90 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks.go` | 18 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks.go` | 19 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks.go` | 33 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks.go` | 40 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks.go` | 44 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks.go` | 53 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks.go` | 71 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks.go` | 93 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks.go` | 98 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks.go` | 127 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks.go` | 128 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks.go` | 133 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks.go` | 139 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks.go` | 142 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks.go` | 143 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks_test.go` | 17 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks_test.go` | 18 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks_test.go` | 36 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks_test.go` | 38 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks_test.go` | 43 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks_test.go` | 45 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks_test.go` | 83 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks_test.go` | 85 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks_test.go` | 86 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks_test.go` | 110 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks_test.go` | 111 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks_test.go` | 122 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks_test.go` | 123 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks_test.go` | 145 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks_test.go` | 146 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks_test.go` | 258 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks_test.go` | 273 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks_test.go` | 274 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks_test.go` | 275 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks_test.go` | 303 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks_test.go` | 304 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks_test.go` | 305 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks_test.go` | 306 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks_test.go` | 307 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks_test.go` | 308 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks_test.go` | 327 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks_test.go` | 329 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks_test.go` | 331 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks_test.go` | 333 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks_test.go` | 339 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks_test.go` | 348 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks_test.go` | 350 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks_test.go` | 352 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks_test.go` | 354 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks_test.go` | 356 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msggetblocks_test.go` | 381 | `getblock` | `getblock` | No | Same RPC — works identically. |
| `wire/msginv.go` | 24 | `getblock` | `getblock` | No | Same RPC — works identically. |

## Quick Replace Guide

### `validateaddress` → `z_validateaddress`

**Validates z-addresses (zs... prefix).**

```python
# Before (Bitcoin):
result = rpc.call("validateaddress", [...])

# After (Zcash shielded):
from zcash_rpc import ZcashRPC
zrpc = ZcashRPC(port=18232)
result = zrpc.z_validateaddress(...)
```

### `dumpprivkey` → `z_exportkey`

**Exports shielded spending key for z-address.**

```python
# Before (Bitcoin):
result = rpc.call("dumpprivkey", [...])

# After (Zcash shielded):
from zcash_rpc import ZcashRPC
zrpc = ZcashRPC(port=18232)
result = zrpc.z_exportkey(...)
```

### `getbalance` → `z_gettotalbalance`

**Returns {transparent, private, total}. Use 'private' for shielded balance.**

```python
# Before (Bitcoin):
result = rpc.call("getbalance", [...])

# After (Zcash shielded):
from zcash_rpc import ZcashRPC
zrpc = ZcashRPC(port=18232)
result = zrpc.z_gettotalbalance(...)
```

### `getnewaddress` → `z_getnewaddress`

**Pass 'sapling' for shielded address. Returns zs... prefix.**

```python
# Before (Bitcoin):
result = rpc.call("getnewaddress", [...])

# After (Zcash shielded):
from zcash_rpc import ZcashRPC
zrpc = ZcashRPC(port=18232)
result = zrpc.z_getnewaddress(...)
```

### `importprivkey` → `z_importkey`

**Imports shielded spending key. Triggers rescan.**

```python
# Before (Bitcoin):
result = rpc.call("importprivkey", [...])

# After (Zcash shielded):
from zcash_rpc import ZcashRPC
zrpc = ZcashRPC(port=18232)
result = zrpc.z_importkey(...)
```

### `listreceivedbyaddress` → `z_listreceivedbyaddress`

**Lists amounts received by a shielded address.**

```python
# Before (Bitcoin):
result = rpc.call("listreceivedbyaddress", [...])

# After (Zcash shielded):
from zcash_rpc import ZcashRPC
zrpc = ZcashRPC(port=18232)
result = zrpc.z_listreceivedbyaddress(...)
```

### `listunspent` → `z_listunspent`

**Lists shielded notes. Different schema from transparent listunspent.**

```python
# Before (Bitcoin):
result = rpc.call("listunspent", [...])

# After (Zcash shielded):
from zcash_rpc import ZcashRPC
zrpc = ZcashRPC(port=18232)
result = zrpc.z_listunspent(...)
```

### `sendtoaddress` → `z_sendmany`

**Async operation — returns opid. Supports multiple recipients + memos.**

```python
# Before (Bitcoin):
result = rpc.call("sendtoaddress", [...])

# After (Zcash shielded):
from zcash_rpc import ZcashRPC
zrpc = ZcashRPC(port=18232)
opid = zrpc.z_sendmany(from_addr, [{"address": to_zaddr, "amount": 1.0}])
result = zrpc.wait_for_operation(opid)  # Blocks until confirmed
```
