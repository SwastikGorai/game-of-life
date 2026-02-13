export class UnsupportedWebGPUError extends Error {}

export interface WebGPURenderer {
  render(cells: Uint8Array, width: number, height: number): void;
  resize(): void;
  destroy(): void;
}

const shaderCode = /* wgsl */ `
struct Params {
  width: u32,
  height: u32,
  _pad0: u32,
  _pad1: u32,
}

struct VsOut {
  @builtin(position) pos: vec4<f32>,
  @location(0) uv: vec2<f32>,
}

@group(0) @binding(0) var cellTex: texture_2d<u32>;
@group(0) @binding(1) var<uniform> params: Params;

@vertex
fn vsMain(@builtin(vertex_index) idx: u32) -> VsOut {
  var positions = array<vec2<f32>, 3>(
    vec2<f32>(-1.0, -1.0),
    vec2<f32>(-1.0, 3.0),
    vec2<f32>(3.0, -1.0)
  );

  var out: VsOut;
  out.pos = vec4<f32>(positions[idx], 0.0, 1.0);
  out.uv = (out.pos.xy + vec2<f32>(1.0, 1.0)) * 0.5;
  return out;
}

@fragment
fn fsMain(input: VsOut) -> @location(0) vec4<f32> {
  let safeU = clamp(input.uv.x, 0.0, 0.999999);
  let safeV = clamp(input.uv.y, 0.0, 0.999999);
  let dims = vec2<f32>(f32(params.width), f32(params.height));
  let texCoord = vec2<i32>(
    i32(floor(safeU * dims.x)),
    i32(floor(safeV * dims.y))
  );

  let state = textureLoad(cellTex, texCoord, 0).r;
  let dead = vec3<f32>(0.03, 0.06, 0.08);
  let alive = vec3<f32>(0.95, 0.82, 0.35);
  let color = select(dead, alive, state > 0u);
  return vec4<f32>(color, 1.0);
}
`;

export async function createWebGPURenderer(canvas: HTMLCanvasElement): Promise<WebGPURenderer> {
  if (!('gpu' in navigator)) {
    throw new UnsupportedWebGPUError('WebGPU is unavailable in this browser. Use a recent Chromium-based browser or Safari Technology Preview.');
  }

  const adapter = await navigator.gpu.requestAdapter();
  if (!adapter) {
    throw new Error('Unable to get a GPU adapter for WebGPU.');
  }

  const device = await adapter.requestDevice();
  const context = canvas.getContext('webgpu');
  if (!context) {
    throw new Error('Unable to create WebGPU canvas context.');
  }

  const format = navigator.gpu.getPreferredCanvasFormat();
  context.configure({
    device,
    format,
    alphaMode: 'opaque'
  });

  const uniformBuffer = device.createBuffer({
    size: 16,
    usage: GPUBufferUsage.UNIFORM | GPUBufferUsage.COPY_DST
  });

  const shaderModule = device.createShaderModule({ code: shaderCode });
  const pipeline = device.createRenderPipeline({
    layout: 'auto',
    vertex: {
      module: shaderModule,
      entryPoint: 'vsMain'
    },
    fragment: {
      module: shaderModule,
      entryPoint: 'fsMain',
      targets: [{ format }]
    },
    primitive: {
      topology: 'triangle-list'
    }
  });

  let boardWidth = 1;
  let boardHeight = 1;
  let rowPitch = 256;
  let uploadBuffer = new Uint8Array(rowPitch);
  let cellTexture = device.createTexture({
    size: { width: 1, height: 1, depthOrArrayLayers: 1 },
    format: 'r8uint',
    usage: GPUTextureUsage.TEXTURE_BINDING | GPUTextureUsage.COPY_DST
  });
  let bindGroup = createBindGroup();

  function createBindGroup(): GPUBindGroup {
    return device.createBindGroup({
      layout: pipeline.getBindGroupLayout(0),
      entries: [
        { binding: 0, resource: cellTexture.createView() },
        { binding: 1, resource: { buffer: uniformBuffer } }
      ]
    });
  }

  function alignedBytesPerRow(width: number): number {
    const align = 256;
    return Math.ceil(width / align) * align;
  }

  function resizeCanvasToDisplaySize(): void {
    const dpr = Math.max(1, window.devicePixelRatio || 1);
    const displayWidth = Math.max(1, Math.floor(canvas.clientWidth * dpr));
    const displayHeight = Math.max(1, Math.floor(canvas.clientHeight * dpr));
    if (canvas.width !== displayWidth || canvas.height !== displayHeight) {
      canvas.width = displayWidth;
      canvas.height = displayHeight;
    }
  }

  function ensureBoardResources(width: number, height: number): void {
    if (width === boardWidth && height === boardHeight) {
      return;
    }

    boardWidth = width;
    boardHeight = height;
    rowPitch = alignedBytesPerRow(width);
    uploadBuffer = new Uint8Array(rowPitch * height);

    cellTexture.destroy();
    cellTexture = device.createTexture({
      size: { width, height, depthOrArrayLayers: 1 },
      format: 'r8uint',
      usage: GPUTextureUsage.TEXTURE_BINDING | GPUTextureUsage.COPY_DST
    });

    bindGroup = createBindGroup();

    const params = new Uint32Array([width, height, 0, 0]);
    device.queue.writeBuffer(uniformBuffer, 0, params);
  }

  function copyCellsToStaging(cells: Uint8Array, width: number, height: number): void {
    uploadBuffer.fill(0);
    for (let y = 0; y < height; y++) {
      const dstStart = y * rowPitch;
      const srcStart = y * width;
      for (let x = 0; x < width; x++) {
        uploadBuffer[dstStart+x] = cells[srcStart+x] === 0 ? 0 : 1;
      }
    }
  }

  resizeCanvasToDisplaySize();

  return {
    render(cells, width, height) {
      if (width < 1 || height < 1) {
        return;
      }
      if (cells.length !== width * height) {
        throw new Error(`Invalid cell buffer size: got ${cells.length}, expected ${width * height}`);
      }

      ensureBoardResources(width, height);
      copyCellsToStaging(cells, width, height);

      device.queue.writeTexture(
        { texture: cellTexture },
        uploadBuffer,
        {
          offset: 0,
          bytesPerRow: rowPitch,
          rowsPerImage: height
        },
        {
          width,
          height,
          depthOrArrayLayers: 1
        }
      );

      resizeCanvasToDisplaySize();

      const encoder = device.createCommandEncoder();
      const view = context.getCurrentTexture().createView();
      const pass = encoder.beginRenderPass({
        colorAttachments: [
          {
            view,
            clearValue: { r: 0, g: 0, b: 0, a: 1 },
            loadOp: 'clear',
            storeOp: 'store'
          }
        ]
      });

      pass.setPipeline(pipeline);
      pass.setBindGroup(0, bindGroup);
      pass.draw(3, 1, 0, 0);
      pass.end();

      device.queue.submit([encoder.finish()]);
    },
    resize() {
      resizeCanvasToDisplaySize();
    },
    destroy() {
      cellTexture.destroy();
      uniformBuffer.destroy();
    }
  };
}
