---
type: Concept
title: Wire Codec & QuickFIX Spec
description: FIX message representation, repeating groups, SOH wire codec, and QuickFIX XML data dictionary loading.
resource: fixmsg/wire-codec
tags: [fixmsg, codec, spec, repeating-group, wire]
timestamp: 2027-01-02T02:45:30Z
generated: antigravity-agent
verified: engineering-lead
status: active
---

# Wire Codec & QuickFIX Spec

## Message Model (`fixmsg`)

- `FixFragment` (`map[int]any`): stores scalar values as `string` and repeating groups as `*RepeatingGroup`.
- `FixMessage`: embeds `FixFragment`, holds an optional `Codec` interface (`Serialise`, `Parse`), `Time`, `Direction`, and `RawMessage`.
- `ToWire()` calls `SetLenAndChecksum()` (computing tag `9` `BodyLength` and tag `10` `CheckSum` over all fields excluding `8`, `9`, `10`), then delegates to `m.Codec.Serialise(m)` or `defaultSerialise(m)`.
- `LoadFix(buf)` clears stale tags before loading `parsed.FixFragment` and copies `buf` into `RawMessage`.
- Canonical tag ordering (`tags.go`): `HeaderTags` first, body tags sorted numerically, `TrailerTags` (`93`, `89`, `10`) last. Repeating group members emit `RepeatingGroup.FirstTag` first before sorting remaining member tags.

## Wire Codec (`fixmsg/codec`)

- `codec.New(spec)` creates a `Codec` with `SOH` (`\x01`) separator; `codec.NewNoGroups()` disables repeating group parsing.
- `WithSeparator(sep)` returns a copy with a custom delimiter (e.g., `|` for CLI/debugging).
- When `Spec != nil` and `MsgType` (tag `35`) is found in the first 6 fields, `Parse` uses `MessageSpec.Groups` to parse `RepeatingGroup` and nested sub-groups.

## QuickFIX XML Spec (`fixmsg/spec`)

- `spec.Load(filename)` and `spec.LoadBytes(data)` unmarshal QuickFIX XML into `FixSpec` (`Tags`, `MessagesByType`, `MessagesByName`); `TagNumber` is nil-safe.
- Expands `<component>` references recursively into `MessageSpec` and `GroupSpec` (`FirstTag` preserved from the first group field, `Tags`, `RequiredTags`, `NestedGroups`).

## Related Concepts

- [Root Index](./index.md)
- [Architecture Overview](./architecture-overview.md)
- [Session, Engine & Persistence](./session-and-engine.md)
