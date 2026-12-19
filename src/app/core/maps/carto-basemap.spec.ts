import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { CARTO_ATTRIBUTION, cartoLightTileUrl, cartoTileUrl } from './carto-basemap';

type RuntimeWindow = Window & {
  __NAMMATN_RUNTIME_CONFIG__?: { cartoBasemapApiKey?: unknown };
};

const runtimeWindow = window as RuntimeWindow;

describe('CARTO basemap runtime configuration', () => {
  beforeEach(() => {
    delete runtimeWindow.__NAMMATN_RUNTIME_CONFIG__;
  });

  afterEach(() => {
    delete runtimeWindow.__NAMMATN_RUNTIME_CONFIG__;
  });

  it('does not request unkeyed tiles when runtime configuration is absent', () => {
    expect(cartoLightTileUrl()).toBeNull();
  });

  it('builds the keyed Positron raster URL from runtime configuration', () => {
    runtimeWindow.__NAMMATN_RUNTIME_CONFIG__ = { cartoBasemapApiKey: ' test_key-123 ' };

    expect(cartoLightTileUrl()).toBe(
      'https://{s}.basemaps.cartocdn.com/rastertiles/light_all/{z}/{x}/{y}{r}.png?key=test_key-123'
    );
    expect(CARTO_ATTRIBUTION).toContain('OpenStreetMap');
    expect(CARTO_ATTRIBUTION).toContain('CARTO');
  });

  it('builds the keyed Dark Matter raster URL for dark mode', () => {
    runtimeWindow.__NAMMATN_RUNTIME_CONFIG__ = { cartoBasemapApiKey: 'test_key-123' };

    expect(cartoTileUrl(true)).toBe(
      'https://{s}.basemaps.cartocdn.com/rastertiles/dark_all/{z}/{x}/{y}{r}.png?key=test_key-123'
    );
    expect(cartoTileUrl(false)).toBe(cartoLightTileUrl());
  });
});
