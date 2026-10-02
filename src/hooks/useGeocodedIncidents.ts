import { useEffect, useMemo, useRef, useState } from "react";
import { Incident } from "@/data/mockData";
import {
    reverseGeocode,
    formatAddress,
    GeocodingResult,
} from "@/servicies/geocoding";

export interface GeocodedIncident extends Incident {
    snappedCoordinates: {
        lat: number;
        lng: number;
    };
    geocoded: GeocodingResult | null;
    resolvedAddress: string | null;
    isGeocoded: boolean;
}

export function useGeocodedIncidents(
    incidents: Incident[]
): {
    geocodedIncidents: GeocodedIncident[];
    isLoading: boolean;
    progress: number;
} {
    const [items, setItems] = useState<
        Map<string, GeocodedIncident>
    >(new Map());

    const [progress, setProgress] = useState(0);
    const [isLoading, setIsLoading] = useState(false);

    const processedRef = useRef<Set<string>>(new Set());

    useEffect(() => {
        let cancelled = false;

        const initial = new Map<string, GeocodedIncident>();

        for (const inc of incidents) {
            initial.set(inc.id, {
                ...inc,
                snappedCoordinates: {
                    ...inc.coordinates,
                },
                geocoded: null,
                resolvedAddress: null,
                isGeocoded: false,
            });
        }

        setItems(initial);

        async function run() {
            setIsLoading(true);

            let done = 0;

            for (const inc of incidents) {
                if (cancelled) return;

                if (processedRef.current.has(inc.id)) {
                    done++;
                    continue;
                }

                try {
                    const geo = await reverseGeocode(
                        inc.coordinates.lat,
                        inc.coordinates.lng
                    );

                    if (cancelled) return;

                    setItems((prev) => {
                        const next = new Map(prev);

                        next.set(inc.id, {
                            ...inc,
                            snappedCoordinates: geo
                                ? {
                                    lat: geo.lat,
                                    lng: geo.lng,
                                }
                                : {
                                    ...inc.coordinates,
                                },
                            geocoded: geo,
                            resolvedAddress: geo
                                ? formatAddress(geo)
                                : null,
                            isGeocoded: true,
                        });

                        return next;
                    });

                    processedRef.current.add(inc.id);
                } catch (error) {
                    console.error(error);
                }

                done++;

                setProgress(
                    Math.round(
                        (done / incidents.length) * 100
                    )
                );
            }

            if (!cancelled) {
                setProgress(100);
                setIsLoading(false);
            }
        }

        run();

        return () => {
            cancelled = true;
        };
    }, [incidents]);

    const geocodedIncidents = useMemo(() => {
        return incidents.map(
            (inc) =>
                items.get(inc.id) ?? {
                    ...inc,
                    snappedCoordinates: {
                        ...inc.coordinates,
                    },
                    geocoded: null,
                    resolvedAddress: null,
                    isGeocoded: false,
                }
        );
    }, [incidents, items]);

    return {
        geocodedIncidents,
        progress,
        isLoading,
    };
}