// Package agent is a small merge-resolution agent built in learning phases.
//
// Phase B1: Message list as working memory, ScriptedModel, Loop.Run
// (success / step-cap fail closed).
// Phase B2: validate_syntax tool wrapping syntax.ValidateSyntax.
// Phase B3: Plan defines success criteria; Loop verifies before accept.
// Phase B4: FileMemory carries short decisions into the next chunk.
//
// Wiring: ResolveChunk + ResolveModel; engine uses them when
// ASYNC_MERGE_AGENT=1 (see engine.Options.UseAgent).
package agent



