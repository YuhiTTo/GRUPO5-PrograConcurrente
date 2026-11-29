#!/usr/bin/env python3
"""Load real OECE procedures into the running API so the dashboard has data.

Picks a random sample of procedures published in a given year from
data/main.csv and sends each one to POST /api/v1/predicciones with an
admin or analyst token. Only the standard library is used.

Usage:
    API_USUARIO=analista API_CLAVE=... python3 scripts/cargar_demo.py -n 60
"""
import argparse
import csv
import json
import os
import random
import sys
import urllib.error
import urllib.request

csv.field_size_limit(sys.maxsize)


def request(url, body=None, token=None):
    headers = {"Content-Type": "application/json"}
    if token:
        headers["Authorization"] = f"Bearer {token}"
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(url, data=data, headers=headers, method="POST" if data else "GET")
    with urllib.request.urlopen(req, timeout=10) as resp:
        return json.load(resp)


def sample_rows(path, year, size, seed):
    """Reservoir sample of open-tender rows published in the given year."""
    rng = random.Random(seed)
    chosen, seen = [], 0
    with open(path, newline="", encoding="utf-8") as handle:
        for row in csv.DictReader(handle):
            published = row.get("tender_datePublished") or ""
            if not published.startswith(str(year)) or not row.get("tender_title"):
                continue
            seen += 1
            if len(chosen) < size:
                chosen.append(row)
            else:
                slot = rng.randrange(seen)
                if slot < size:
                    chosen[slot] = row
    return chosen


def to_input(row):
    return {
        "ocid": row["ocid"],
        "metodo": row.get("tender_procurementMethod", ""),
        "categoria": row.get("tender_mainProcurementCategory", ""),
        "fecha_publicacion": row["tender_datePublished"][:10],
        "buyer_id": row.get("buyer_id", ""),
        "metodo_detalle": row.get("tender_procurementMethodDetails", ""),
        "titulo": row["tender_title"][:300],
        "descripcion": (row.get("tender_description") or "")[:1000],
    }


def main():
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("-api", default="http://localhost:8081", help="API base URL (nginx proxy by default)")
    parser.add_argument("-csv", default="data/main.csv", help="OECE procedures CSV")
    parser.add_argument("-anio", type=int, default=2025, help="publication year to sample")
    parser.add_argument("-n", type=int, default=60, help="number of procedures to send")
    parser.add_argument("-semilla", type=int, default=7, help="random seed")
    args = parser.parse_args()

    user, password = os.environ.get("API_USUARIO"), os.environ.get("API_CLAVE")
    if not user or not password:
        sys.exit("Set API_USUARIO and API_CLAVE (any API user).")

    token = request(f"{args.api}/api/v1/auth/login", {"usuario": user, "clave": password})["token"]
    rows = sample_rows(args.csv, args.anio, args.n, args.semilla)
    sent = high = 0
    for row in rows:
        try:
            result = request(f"{args.api}/api/v1/predicciones", to_input(row), token)
        except urllib.error.HTTPError as error:
            print(f"skip {row['ocid']}: HTTP {error.code}", file=sys.stderr)
            continue
        sent += 1
        high += result.get("clase_predicha") == 1
    print(f"{sent} predictions saved ({high} higher risk) from {len(rows)} sampled procedures of {args.anio}.")


if __name__ == "__main__":
    main()
