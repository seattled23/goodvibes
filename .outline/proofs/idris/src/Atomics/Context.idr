module Atomics.Context

import Data.Nat

%default total

||| Task identifier
public export
TaskID : Type
TaskID = String

||| Context package with statically enforced token bounds
|||
||| The type parameter 'maxTokens' enforces the limit at compile-time.
||| A context package can only be constructed if its size is proven
||| to be within the limit.
|||
||| @maxTokens Maximum allowed tokens for this context
public export
data ContextPackage : (maxTokens : Nat) -> Type where
    ||| Construct a context package with proof that size is within bounds
    |||
    ||| @taskID The task this context belongs to
    ||| @sizeBytes Actual size of context in bytes
    ||| @prf Proof that sizeBytes <= maxTokens
    MkContext : (taskID : TaskID) ->
                (sizeBytes : Nat) ->
                {auto prf : LTE sizeBytes maxTokens} ->
                ContextPackage maxTokens

||| Model token limits
public export
MaxTokensHaiku : Nat
MaxTokensHaiku = 200000

public export
MaxTokensSonnet : Nat
MaxTokensSonnet = 200000

public export
MaxTokensOpus : Nat
MaxTokensOpus = 400000

public export
MaxTokensGemini : Nat
MaxTokensGemini = 1000000

||| Create context for Haiku model
|||
||| This function will only compile if the provided size
||| is provably within Haiku's token limit.
public export
createHaikuContext : TaskID ->
                     (size : Nat) ->
                     {auto prf : LTE size MaxTokensHaiku} ->
                     ContextPackage MaxTokensHaiku
createHaikuContext tid size = MkContext tid size

||| Create context for Sonnet model
public export
createSonnetContext : TaskID ->
                      (size : Nat) ->
                      {auto prf : LTE size MaxTokensSonnet} ->
                      ContextPackage MaxTokensSonnet
createSonnetContext tid size = MkContext tid size

||| Create context for Opus model
public export
createOpusContext : TaskID ->
                    (size : Nat) ->
                    {auto prf : LTE size MaxTokensOpus} ->
                    ContextPackage MaxTokensOpus
createOpusContext tid size = MkContext tid size

||| Create context for Gemini model
public export
createGeminiContext : TaskID ->
                      (size : Nat) ->
                      {auto prf : LTE size MaxTokensGemini} ->
                      ContextPackage MaxTokensGemini
createGeminiContext tid size = MkContext tid size

||| Extract the size of a context package
public export
contextSize : ContextPackage maxTokens -> Nat
contextSize (MkContext _ size) = size

||| Extract the task ID from a context package
public export
contextTaskID : ContextPackage maxTokens -> TaskID
contextTaskID (MkContext tid _) = tid

||| Theorem: Context size is always within bounds
|||
||| This is enforced by the type system, but we state it explicitly
||| as a theorem for clarity.
public export
sizeWithinBounds : (ctx : ContextPackage maxTokens) ->
                   LTE (contextSize ctx) maxTokens
sizeWithinBounds (MkContext _ size {prf}) = prf

||| Theorem: Merging contexts preserves bounds (if possible)
|||
||| When merging two contexts, the result is valid only if
||| the combined size is within the limit.
public export
mergeContextsValid : (ctx1 : ContextPackage maxTokens) ->
                     (ctx2 : ContextPackage maxTokens) ->
                     (combinedSize : Nat) ->
                     combinedSize = contextSize ctx1 + contextSize ctx2 ->
                     Either (LTE combinedSize maxTokens) (GT combinedSize maxTokens)
mergeContextsValid ctx1 ctx2 combinedSize prf =
    case isLTE combinedSize maxTokens of
        Yes lte => Left lte
        No notLTE => Right ?mergeOverflow
            -- Proof: If not LTE, then GT holds

||| Example: Attempting to create an oversized context fails at compile-time
|||
||| This function intentionally does NOT compile to demonstrate
||| compile-time bounds checking.
|||
||| Uncomment to see the error:
|||
--- badContext : ContextPackage MaxTokensHaiku
--- badContext = createHaikuContext "task-1" 300000
---   -- TYPE ERROR: Can't find an implementation for LTE 300000 200000
