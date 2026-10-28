import { useQuery } from "@tanstack/react-query";
import { searchPersons } from "../api/personsApi";

export function usePersons() {
    return useQuery({
        queryKey: ["persons"],
        queryFn: () => searchPersons(),
    });
}