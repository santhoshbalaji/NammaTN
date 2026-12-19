#!/usr/bin/env python3
"""Normalize complete, cached TNGIS WFS responses for the reviewed refresh.

Preserves source object IDs, geometry and response hashes. The gzip timestamp
is fixed for reproducibility. A retrieval date is not the dataset's survey date.
"""
import argparse
import gzip
import hashlib
import json
import re
from pathlib import Path
from urllib.parse import urlencode

ROOT = Path(__file__).resolve().parents[2]
LAYERS = {'police_stations': 1315, 'tn_substation': 1872, 'reservoir': 90, 'highways_division_gis': 45}


def build(cache):
    result = dict(checkedOn='2026-10-13', sources=[], stations=[], substations=[], reservoirs=[], divisions=[], hospitals=[])
    for layer, count in LAYERS.items():
        raw = (cache / ('gis-' + layer + '.raw')).read_bytes()
        data = json.loads(raw)
        features = data['features']
        assert len(features) == data['totalFeatures'] == count
        assert len({f['properties']['object_id'] for f in features}) == count
        url = 'https://tngis.tn.gov.in/tngismaps/wfs?' + urlencode(dict(service='WFS', version='1.0.0', request='GetFeature', typeName='generic_viewer:' + layer, outputFormat='application/json', srsName='EPSG:4326', maxFeatures=10000))
        result['sources'].append(dict(url=url, retrievedOn=result['checkedOn'], sha256=hashlib.sha256(raw).hexdigest()))
        for feature in sorted(features, key=lambda f: f['properties']['object_id']):
            p, g = feature['properties'], feature['geometry']
            assert g and g['coordinates']
            common = dict(Source='tngis', GeomJSON=json.dumps(g, separators=(',', ':')))
            oid = p['object_id']
            if layer == 'police_stations':
                lon, lat = g['coordinates']
                assert 76 <= lon <= 81 and 8 <= lat <= 14 and p['status'] is True
                result['stations'].append(dict(sourceKey=f'tngis:police_stations:{oid}', name=p['ps_name'].strip(), latitude=lat, longitude=lon))
            elif layer == 'tn_substation':
                # TNGIS does not publish the current operator. Do not infer an
                # operator from GRID/NON GRID or repeat the obsolete TANGEDCO name.
                kv = re.match(r'\d+', str(p.get('volt_ratio') or '').strip())
                values = dict(SourceRef=f'substation:{oid}', Name=p['sub_station'].strip(), CircleName=p.get('circle_name') or '', VoltageKV=int(kv[0]) if kv else None)
                for dest, src in [('CapacityMVA','total_capacity'), ('MaxDemandMVA','max_d_mva'), ('TransformerCount','no_pr_tr'), ('InFeederCount','number_of_in_feeder'), ('OutFeederCount','number_of_out_feeder')]:
                    values[dest] = p.get(src) if (p.get(src) or 0) > 0 else None
                values['InFeeders'] = list(dict.fromkeys(str(p[k]).strip() for k in ['in_feeder','in_feeder_one','in_feeder_two'] if p.get(k) and str(p[k]).strip().upper() not in ['NA','N/A','NONE','NIL','-'])) or None
                result['substations'].append(dict(common, **values))
            elif layer == 'reservoir':
                result['reservoirs'].append(dict(common, SourceRef=f'reservoir:{oid}', Name=p['reservoir_name'].strip(), AssetType='reservoir', BasinName=p.get('basin_name') or '', Custodian='WRD'))
            else:
                result['divisions'].append(dict(common, SourceRef=f'division:{oid}', Name=p['division_name'].strip()+' Division', AssetType='division', CircleName=p.get('circle_name') or ''))
    raw = (cache / 'gis-health.raw').read_bytes()
    health = json.loads(raw)
    assert health['totalFeatures'] == len(health['features']) == 11289
    receipt = json.loads((cache / 'health-full.jsonl').read_text().strip())
    result['sources'].append(dict(url=receipt['url'], retrievedOn=result['checkedOn'], sha256=hashlib.sha256(raw).hexdigest()))
    types = {'MCH': 'Medical College', 'DH': 'District', 'SDH': 'Government Hospital', 'PHC': 'PHC', 'CHC': 'CHC'}
    for f in sorted(health['features'], key=lambda f: f['properties']['reference_id']):
        p = f['properties']
        if p['facility_type'] not in types:
            continue  # HSC is not a hospital type supported by this directory.
        lon, lat = f['geometry']['coordinates']
        assert 76 <= lon <= 81 and 8 <= lat <= 14
        result['hospitals'].append(dict(ExternalRef=f"tngis:health:{p['reference_id']}", Name=p['facility_name'].strip(), HospitalType=types[p['facility_type']], DistrictName=p['district_name'], Latitude=lat, Longitude=lon, Source='TNGIS all_health_facilities'))
    assert len(result['hospitals']) == len({h['ExternalRef'] for h in result['hospitals']}) == 2621
    return result


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('cache', type=Path)
    args = parser.parse_args()
    result = build(args.cache)
    output = ROOT / 'backend/internal/store/data/spatial-2026-10-13.json.gz'
    output.write_bytes(gzip.compress(json.dumps(result, ensure_ascii=False, separators=(',', ':')).encode(), mtime=0))
    print(json.dumps({k: len(result[k]) for k in ['stations','substations','reservoirs','divisions','hospitals']}))
