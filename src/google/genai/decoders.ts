// src/google/genai/decoders.ts
export class TextDecoderStreamTransformer implements Transformer<Uint8Array, string> {
  private decoder = new TextDecoder('utf-8', { fatal: false });
  private carryBuffer: Uint8Array | null = null;

  transform(chunk: Uint8Array, controller: TransformStreamDefaultController<string>) {
    let buffer = chunk;
    if (this.carryBuffer) {
      buffer = concatUint8Arrays(this.carryBuffer, chunk);
    }
    // FIX: Extract trailing incomplete UTF8 boundaries to avoid split artifacts
    const boundaryIndex = findLastValidUtf8Boundary(buffer);
    if (boundaryIndex < buffer.length) {
      this.carryBuffer = buffer.slice(boundaryIndex);
      buffer = buffer.slice(0, boundaryIndex);
    } else {
      this.carryBuffer = null;
    }
    controller.enqueue(this.decoder.decode(buffer, { stream: true }));
  }
}