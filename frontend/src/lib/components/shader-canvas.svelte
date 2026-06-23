<!-- Shoutout https://shaders.paper.design/ for designing great shader -->

<script lang="ts">
	import { onMount } from 'svelte';

	type Vec4 = [number, number, number, number];
	type Vec3 = [number, number, number];
	type Status = 'idle' | 'running' | 'error';

	// transitionSpeed — controls the speed of the crossfade (higher = faster morph)
	const CONFIG = {
		transitionSpeed: 4.0,
		scale: 0.2,
		pxSize: 4,
		ditherType: 4,
		presets: {
			// weight: [Idle, Running, Error]
			idle: { speed: 0.3, cssVar: '--accent-5', weight: [1, 0, 0] as Vec3 },
			running: { speed: 1.35, cssVar: '--accent-1', weight: [0, 1, 0] as Vec3 },
			error: { speed: 1.0, cssVar: '--accent-2', weight: [0, 0, 1] as Vec3 }
		}
	};

	interface Props {
		status?: Status;
		class?: string;
		style?: string;
	}

	let { status = 'idle' as Status, class: className = '', style = '' }: Props = $props();

	const preset = $derived(CONFIG.presets[status] || CONFIG.presets.idle);

	let canvas: HTMLCanvasElement | undefined;

	let dynamicColors = $state<Record<string, string>>({
		idle: '#64748b',
		running: '#a78bfa',
		error: '#fb7185'
	});

	onMount(() => {
		const root = getComputedStyle(document.documentElement);
		dynamicColors = {
			idle: root.getPropertyValue('--accent-5').trim() || '#64748b',
			running: root.getPropertyValue('--accent-1').trim() || '#a78bfa',
			error: root.getPropertyValue('--accent-2').trim() || '#fb7185'
		};
	});

	// OPTIMIZATION 1: Replaced heavy DOM Canvas context readback with a fast mathematical Hex parser
	function hexToVec4(hex: string): Vec4 {
		const c = hex.replace('#', '');
		let r = 0,
			g = 0,
			b = 0,
			a = 1;
		if (c.length === 3) {
			r = parseInt(c[0] + c[0], 16) / 255;
			g = parseInt(c[1] + c[1], 16) / 255;
			b = parseInt(c[2] + c[2], 16) / 255;
		} else if (c.length >= 6) {
			r = parseInt(c.substring(0, 2), 16) / 255;
			g = parseInt(c.substring(2, 4), 16) / 255;
			b = parseInt(c.substring(4, 6), 16) / 255;
			if (c.length === 8) a = parseInt(c.substring(6, 8), 16) / 255;
		}
		return [r, g, b, a];
	}

	const colorFrontVec4 = $derived(hexToVec4(dynamicColors[status] || dynamicColors.idle));

	const VERT = `#version 300 es
in vec2 a_position;
void main() {
  gl_Position = vec4(a_position, 0.0, 1.0);
}`;

	const FRAG = `#version 300 es
precision mediump float;

uniform float u_time;
uniform vec2  u_resolution;
uniform float u_pixelRatio;
uniform vec4  u_colorFront;
uniform vec3  u_weights;

out vec4 fragColor;

const float SCALE      = ${CONFIG.scale};
const float PX_SIZE    = ${CONFIG.pxSize}.0;
const int   DITHER_TYPE = ${CONFIG.ditherType};

// --- Noise Functions ---
vec3 permute(vec3 x) { return mod(((x * 34.0) + 1.0) * x, 289.0); }
float snoise(vec2 v) {
  const vec4 C = vec4(0.211324865405187, 0.366025403784439, -0.577350269189626, 0.024390243902439);
  vec2 i  = floor(v + dot(v, C.yy));
  vec2 x0 = v - i + dot(i, C.xx);
  vec2 i1 = (x0.x > x0.y) ? vec2(1.0, 0.0) : vec2(0.0, 1.0);
  vec4 x12 = x0.xyxy + C.xxzz;
  x12.xy -= i1;
  i = mod(i, 289.0);
  vec3 p = permute(permute(i.y + vec3(0.0, i1.y, 1.0)) + i.x + vec3(0.0, i1.x, 1.0));
  vec3 m = max(0.5 - vec3(dot(x0, x0), dot(x12.xy, x12.xy), dot(x12.zw, x12.zw)), 0.0);
  m = m * m; m = m * m;
  vec3 x = 2.0 * fract(p * C.www) - 1.0;
  vec3 h = abs(x) - 0.5;
  vec3 a0 = x - floor(x + 0.5);
  m *= 1.79284291400159 - 0.85373472095314 * (a0 * a0 + h * h);
  vec3 g;
  g.x  = a0.x  * x0.x  + h.x  * x0.y;
  g.yz = a0.yz * x12.xz + h.yz * x12.yw;
  return 130.0 * dot(m, g);
}

float hash21(vec2 p) {
  p = fract(p * vec2(0.3183099, 0.3678794)) + 0.1;
  p += dot(p, p + 19.19);
  return fract(p.x * p.y);
}
float sNoise2(vec2 uv, float t) {
  return 0.5 * snoise(uv - vec2(0.0, 0.3 * t))
       + 0.5 * snoise(2.0 * uv + vec2(0.0, 0.32 * t));
}

// --- Dither Matrices ---
const int b8[64] = int[64](
   0,32, 8,40, 2,34,10,42,48,16,56,24,50,18,58,26,
  12,44, 4,36,14,46, 6,38,60,28,52,20,62,30,54,22,
   3,35,11,43, 1,33, 9,41,51,19,59,27,49,17,57,25,
  15,47, 7,39,13,45, 5,37,63,31,55,23,61,29,53,21
);

float bayer(vec2 uv) {
  ivec2 p = ivec2(fract(uv / 8.0) * 8.0);
  int i = p.y * 8 + p.x;
  return float(b8[i]) / 64.0;
}

void main() {
  float t = 0.5 * u_time;

  float px  = PX_SIZE * u_pixelRatio;
  vec2 pxUV = (gl_FragCoord.xy - 0.5 * u_resolution) / px;
  vec2 cpUV = (floor(pxUV) + 0.5) * px;
  vec2 dUV  = cpUV;

  float minRes = min(u_resolution.x, u_resolution.y);
  float maxRes = max(u_resolution.x, u_resolution.y);

  // Precalculate inverse for faster multiplication instead of division
  float invMaxResScale = 1.0 / (maxRes * SCALE);
  
  float s = 0.0;

  // 1. Idle Shape
  if (u_weights.x > 0.001) {
    vec2 sUV = cpUV * minRes * invMaxResScale / u_pixelRatio + 0.5;
    sUV *= 0.001;
    s += smoothstep(0.3, 0.9, 0.5 + 0.5 * sNoise2(sUV, t)) * u_weights.x;
  }

  // 2. Running Shape
  if (u_weights.y > 0.001) {
    vec2 sUV = cpUV * minRes * invMaxResScale / u_pixelRatio + 0.5;
    sUV *= 0.003;
    for (float i = 1.0; i < 6.0; i++) {
      sUV.x += 0.6 / i * cos(i * 2.5 * sUV.y + t);
      sUV.y += 0.6 / i * cos(i * 1.5 * sUV.x + t);
    }
    s += smoothstep(0.02, 1.0, 0.15 / max(0.001, abs(sin(t - sUV.y - sUV.x)))) * u_weights.y;
  }

  // 3. Error Shape
  if (u_weights.z > 0.001) {
    vec2 sUV = cpUV * invMaxResScale;
    float d = length(sUV);
    s += (sin(pow(d, 1.7) * 7.0 - 3.0 * t) * 0.5 + 0.5) * u_weights.z;
  }

  // Resolve Dither
  float dit = bayer(pxUV);

  float res = step(0.5, s + dit - 0.5);

  fragColor = vec4(u_colorFront.rgb * u_colorFront.a * res, u_colorFront.a * res);
}`;

	onMount(() => {
		if (!canvas) return;

		let raf = 0;
		let ro: ResizeObserver;
		let io: IntersectionObserver;
		let gl: WebGL2RenderingContext | null = null;
		let prog: WebGLProgram | undefined;
		let vert: WebGLShader | undefined;
		let frag: WebGLShader | undefined;
		let buf: WebGLBuffer | undefined;
		let vao: WebGLVertexArrayObject | undefined;

		// Defer WebGL initialization so it doesn't block initial Svelte hydration & painting
		const initTimer = setTimeout(() => {
			if (!canvas) return;
			gl = canvas.getContext('webgl2', { alpha: true, powerPreference: 'low-power' });
			if (!gl) {
				console.error('ShaderCanvas: WebGL2 is not supported.');
				return;
			}

			function compile(type: number, src: string): WebGLShader {
				const sh = gl!.createShader(type)!;
				gl!.shaderSource(sh, src);
				gl!.compileShader(sh);
				if (!gl!.getShaderParameter(sh, gl!.COMPILE_STATUS))
					throw new Error(`Shader compile error:\n${gl!.getShaderInfoLog(sh)}`);
				return sh;
			}

			vert = compile(gl.VERTEX_SHADER, VERT);
			frag = compile(gl.FRAGMENT_SHADER, FRAG);

			prog = gl.createProgram()!;
			gl.attachShader(prog, vert);
			gl.attachShader(prog, frag);
			gl.linkProgram(prog);
			if (!gl.getProgramParameter(prog, gl.LINK_STATUS))
				throw new Error(`Program link error:\n${gl.getProgramInfoLog(prog)}`);
			gl.useProgram(prog);

			vao = gl.createVertexArray()!;
			gl.bindVertexArray(vao);
			buf = gl.createBuffer()!;
			gl.bindBuffer(gl.ARRAY_BUFFER, buf);
			gl.bufferData(
				gl.ARRAY_BUFFER,
				new Float32Array([-1, -1, 1, -1, -1, 1, -1, 1, 1, -1, 1, 1]),
				gl.STATIC_DRAW
			);
			const posLoc = gl.getAttribLocation(prog, 'a_position');
			gl.enableVertexAttribArray(posLoc);
			gl.vertexAttribPointer(posLoc, 2, gl.FLOAT, false, 0, 0);

			const U = Object.fromEntries(
				['u_time', 'u_resolution', 'u_pixelRatio', 'u_colorFront', 'u_weights'].map((n) => [
					n,
					gl!.getUniformLocation(prog!, n)
				])
			);

			// OPTIMIZATION 2: Cache resolution and pixel ratio, only update uniforms on resize
			let lastWidth = 0;
			let lastHeight = 0;

			const resize = () => {
				if (!gl || !canvas) return;
				const dpr = window.devicePixelRatio || 1;
				const w = Math.floor(canvas.clientWidth * dpr);
				const h = Math.floor(canvas.clientHeight * dpr);

				if (lastWidth !== w || lastHeight !== h) {
					canvas.width = w;
					canvas.height = h;
					gl.viewport(0, 0, w, h);
					gl.uniform2f(U.u_resolution, w, h);
					gl.uniform1f(U.u_pixelRatio, dpr);
					lastWidth = w;
					lastHeight = h;
				}
			};
			resize();

			ro = new ResizeObserver(resize);
			ro.observe(canvas);

			// OPTIMIZATION 3: Pause rendering when off-screen to save battery/GPU
			let isVisible = true;
			io = new IntersectionObserver((entries) => {
				isVisible = entries[0].isIntersecting;
			});
			io.observe(canvas);

			let lastTime = performance.now();
			let elapsed = 0;

			let cur = {
				speed: preset.speed,
				color: [...colorFrontVec4] as Vec4,
				weights: [...preset.weight] as Vec3
			};

			const tick = () => {
				raf = requestAnimationFrame(tick);

				// Skip expensive WebGL logic entirely if canvas is not in the viewport
				if (!isVisible) {
					lastTime = performance.now();
					return;
				}

				const now = performance.now();
				const dt = Math.min((now - lastTime) / 1000, 0.1);
				lastTime = now;

				const p = preset;
				const tc = colorFrontVec4;
				const lerpFactor = 1.0 - Math.exp(-CONFIG.transitionSpeed * dt);

				cur.speed += (p.speed - cur.speed) * lerpFactor;
				for (let i = 0; i < 4; i++) cur.color[i] += (tc[i] - cur.color[i]) * lerpFactor;
				for (let i = 0; i < 3; i++) cur.weights[i] += (p.weight[i] - cur.weights[i]) * lerpFactor;

				const weightSum = cur.weights[0] + cur.weights[1] + cur.weights[2];

				elapsed += dt * cur.speed;

				// Notice we dropped resolution and pixel ratio updates from this loop
				gl!.uniform1f(U.u_time, elapsed);
				gl!.uniform4f(U.u_colorFront, cur.color[0], cur.color[1], cur.color[2], cur.color[3]);
				gl!.uniform3f(
					U.u_weights,
					cur.weights[0] / weightSum,
					cur.weights[1] / weightSum,
					cur.weights[2] / weightSum
				);

				gl!.clearColor(0, 0, 0, 0);
				gl!.clear(gl!.COLOR_BUFFER_BIT);
				gl!.drawArrays(gl!.TRIANGLES, 0, 6);
			};

			raf = requestAnimationFrame(tick);
		}, 50); // Small delay to let the browser paint the rest of the UI first

		return () => {
			clearTimeout(initTimer);
			if (raf) cancelAnimationFrame(raf);
			if (ro) ro.disconnect();
			if (io) io.disconnect();
			if (gl) {
				if (prog) gl.deleteProgram(prog);
				if (vert) gl.deleteShader(vert);
				if (frag) gl.deleteShader(frag);
				if (buf) gl.deleteBuffer(buf);
				if (vao) gl.deleteVertexArray(vao);
			}
		};
	});
</script>

<canvas bind:this={canvas} class={className} {style}></canvas>

<style>
	canvas {
		display: block;
		width: 100%;
		height: 100%;
	}
</style>
