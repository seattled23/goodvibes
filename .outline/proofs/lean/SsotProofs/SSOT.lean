namespace SSOT

structure Artifact where
  id : String
  state : String
  deriving DecidableEq

abbrev Store := List Artifact

def uniqueIds (s : Store) : Prop :=
  ∀ (a : Artifact) (b : Artifact), a ∈ s → b ∈ s → a.id = b.id → a = b

theorem insert_preserves_unique (s : Store) (newArt : Artifact) :
  uniqueIds s → (∀ (a : Artifact), a ∈ s → a.id ≠ newArt.id) → uniqueIds (newArt :: s) := by
  intro h_unique h_new
  intro a b ha hb hid
  simp at ha hb
  cases ha with
  | inl ha_eq =>
    cases hb with
    | inl hb_eq => rw [ha_eq, hb_eq]
    | inr hb_in =>
      rw [ha_eq] at hid
      have : newArt.id ≠ b.id := (h_new b hb_in).symm
      rw [←hid] at this
      contradiction
  | inr ha_in =>
    cases hb with
    | inl hb_eq =>
      rw [hb_eq] at hid
      have : a.id ≠ newArt.id := h_new a ha_in
      rw [hid] at this
      contradiction
    | inr hb_in =>
      apply h_unique a b ha_in hb_in hid

end SSOT
