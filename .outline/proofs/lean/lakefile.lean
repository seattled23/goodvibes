import Lake
open Lake DSL

package «ssot-proofs» where
  -- Add any configuration here

@[default_target]
lean_lib «SsotProofs» where
  -- Library configuration
  roots := #[`SsotProofs]
